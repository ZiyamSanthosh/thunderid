// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"context"
	"time"

	"github.com/thunder-id/thunderid/internal/system/eventlistener"
	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	tidsession "github.com/thunder-id/thunderid/pkg/thunderid/services/session"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// TerminationReason names the path that ended a session.
type TerminationReason string

const (
	// TerminationReasonSignOut is a sign-out of one session.
	TerminationReasonSignOut TerminationReason = "sign_out"
	// TerminationReasonSubjectRevocation is an administrative termination of all the subject's sessions.
	TerminationReasonSubjectRevocation TerminationReason = "subject_revocation"
	// TerminationReasonSessionRevocation is a revocation of sessions through the session management API.
	TerminationReasonSessionRevocation TerminationReason = "session_revocation"
)

// NotificationStatus is how a participating application was asked to sign the subject out when its session ended.
type NotificationStatus string

const (
	// NotificationStatusRequested is a sign-out request queued for delivery to the application.
	NotificationStatusRequested NotificationStatus = "requested"
	// NotificationStatusNotSupported is an application that takes no sign-out request.
	NotificationStatusNotSupported NotificationStatus = "not_supported"
	// NotificationStatusFailed is a sign-out request that could not be queued for the application.
	NotificationStatusFailed NotificationStatus = "failed"
)

// NotificationChannel names how an application is asked to sign the subject out.
type NotificationChannel string

// NotificationChannelBackchannelLogout is OpenID Connect Back-Channel Logout.
const NotificationChannelBackchannelLogout NotificationChannel = "backchannel_logout"

// credentialsStatus is what ending a session did to a participant's grants.
type credentialsStatus string

const (
	// credentialsRevoked is a participant whose token family was revoked.
	credentialsRevoked credentialsStatus = "revoked"
	// credentialsNoneHeld is a participant that held no token family to revoke.
	credentialsNoneHeld credentialsStatus = "none_held"
)

// TerminatedSession describes a session the service has ended. Participants are the rows the termination
// deleted, so it is the only remaining record of which applications shared the session.
type TerminatedSession struct {
	SessionID    string
	SubjectID    string
	Participants []Participant
	Reason       TerminationReason
	// Notifications, when not nil, takes how each participating application was asked to sign the subject
	// out. A listener records to it before it returns, never afterwards.
	Notifications NotificationRecorderInterface
}

// TerminationListener is told about every terminated session after the terminating transaction
// commits. The contract is the eventlistener package's.
type TerminationListener = eventlistener.Listener[TerminatedSession]

// TerminationHook registers termination listeners. Initialize hands it to the composition root.
type TerminationHook = eventlistener.Hook[TerminatedSession]

// sessionLive reports whether the session is active and neither of its deadlines has been reached at now.
func sessionLive(s *tidsession.Session, now time.Time) bool {
	return s.State == tidsession.StateActive && !expired(s.IdleExpiresAt, now) && !expired(s.AbsoluteExpiresAt, now)
}

// idleSlide is one refresh of a session's idle deadline: where it moves the deadline, and the bounds a
// session must be within to be moved.
type idleSlide struct {
	// now is the session's new last-active time.
	now time.Time
	// idleExpiresAt is the session's new idle deadline.
	idleExpiresAt time.Time
	// refreshedBefore throttles writes: a session refreshed after it is not moved.
	refreshedBefore time.Time
	// activeAfter and createdAfter keep the idle and absolute timeouts in effect now: a session last
	// active, or created, before them has ended.
	activeAfter  time.Time
	createdAfter time.Time
}

// Participant records an application that has used (joined) an SSO session. A session is shared
// across the applications that authenticate through its flow; each such application is tracked so
// the session's audience is known — the basis for logout and subject-scoped revocation. An application
// signed in under several organization units is one participant per unit, each with its own token family.
type Participant struct {
	// SessionID is the owning session's internal id.
	SessionID string
	// AppID is the participating application's id.
	AppID string
	// OUID is the organization unit the application signed in under, or empty when the sign-in had none.
	OUID string
	// TokenFamilyID is the token family id (tfid) the application's grants in the session share under this
	// organization unit, until it is revoked. Empty for participants recorded before tfid was introduced.
	TokenFamilyID string
	// FirstJoinedAt is when the application first joined the session (write-once).
	FirstJoinedAt time.Time
	// LastActiveAt is refreshed each time the application reuses the session.
	LastActiveAt time.Time
}

// SSOInputs are the transient, request-scoped inputs the SSO-Check, Session and auth assert nodes need to
// resolve or record a session: the inbound handle for the current flow and the flow's identity/version
// (the SSO group key). They are carried on the Go context.Context rather than a NodeContext field, so
// they never persist with the flow context and never enter the reusable engine's public contract.
type SSOInputs struct {
	// Handle is the inbound session handle carried for the current flow (empty if none).
	Handle string
	// FlowID is the current flow's id (the SSO group key).
	FlowID string
	// FlowVersion is the current active version of the flow definition.
	FlowVersion int
}

type ssoInputsContextKey struct{}

// WithSSOInputs returns a context carrying the SSO inputs for the current flow execution.
func WithSSOInputs(ctx context.Context, in SSOInputs) context.Context {
	return context.WithValue(ctx, ssoInputsContextKey{}, in)
}

// SSOInputsFrom returns the SSO inputs carried on the context, or the zero value if none were set.
func SSOInputsFrom(ctx context.Context) SSOInputs {
	if in, ok := ctx.Value(ssoInputsContextKey{}).(SSOInputs); ok {
		return in
	}
	return SSOInputs{}
}

// ClientInfo is the request-scoped client metadata recorded on a session so it can be recognized
// later (the device and the network location it was used from).
type ClientInfo struct {
	// IP is the client IP address.
	IP string
	// UserAgent is the client's User-Agent header.
	UserAgent string
}

// sessionDetail is a live session together with the applications that have joined it.
type sessionDetail struct {
	tidsession.Session
	Participants []Participant
}

// sessionPage is one page of a session listing, with the total number of live sessions that match.
type sessionPage struct {
	Sessions     []sessionDetail
	TotalResults int
}

// endedSession is a session one termination removed, with the participants it had and how each participating
// application was asked to sign the subject out.
type endedSession struct {
	sessionDetail
	// familiesRevoked reports whether revoking the participants' token families stopped their tokens.
	familiesRevoked bool
	notifications   notifications
}

// notification is how one application was asked to sign the subject out.
type notification struct {
	status  NotificationStatus
	channel NotificationChannel
}

// notifications holds, by application id, how the participants of one terminated session were asked to sign the
// subject out. It implements NotificationRecorderInterface.
type notifications map[string]notification

// Record implements NotificationRecorderInterface.
func (n notifications) Record(appID string, status NotificationStatus, channel NotificationChannel) {
	n[appID] = notification{status: status, channel: channel}
}

// participantResponse is an application or an agent that has joined a session under an organization unit. OUID
// is omitted when the sign-in had none, and Type, AppName and AppLogoURL when they can't be resolved. Credentials,
// Notification and Channel are set only on the sessions a revocation returns, and Channel only when a sign-out
// request was made.
type participantResponse struct {
	AppID         string                   `json:"appId"`
	OUID          string                   `json:"ouId,omitempty"`
	Type          providers.EntityCategory `json:"type,omitempty"`
	AppName       string                   `json:"appName,omitempty"`
	AppLogoURL    string                   `json:"appLogoUrl,omitempty"`
	FirstJoinedAt string                   `json:"firstJoinedAt"`
	LastActiveAt  string                   `json:"lastActiveAt"`
	Credentials   credentialsStatus        `json:"credentials,omitempty"`
	Notification  NotificationStatus       `json:"notification,omitempty"`
	Channel       NotificationChannel      `json:"channel,omitempty"`
}

// sessionResponse is the API view of a live session. It never carries the session handle, the
// checkpoint contexts or the token family ids. SubjectType and SubjectDisplayName are omitted when they can't be
// resolved, and SubjectDisplayName on the caller's own sessions. IsCurrent is set only on the caller's own sessions.
type sessionResponse struct {
	ID                 string                   `json:"id"`
	Type               tidsession.Type          `json:"type"`
	SubjectType        providers.EntityCategory `json:"subjectType,omitempty"`
	SubjectID          string                   `json:"subjectId"`
	SubjectDisplayName string                   `json:"subjectDisplayName,omitempty"`
	UserAgent          string                   `json:"userAgent,omitempty"`
	CreationIP         string                   `json:"creationIp,omitempty"`
	LastActiveIP       string                   `json:"lastActiveIp,omitempty"`
	AuthenticatedAt    string                   `json:"authenticatedAt"`
	CreatedAt          string                   `json:"createdAt"`
	LastActiveAt       string                   `json:"lastActiveAt"`
	IdleExpiresAt      string                   `json:"idleExpiresAt,omitempty"`
	AbsoluteExpiresAt  string                   `json:"absoluteExpiresAt,omitempty"`
	IsCurrent          *bool                    `json:"isCurrent,omitempty"`
	Participants       []participantResponse    `json:"participants"`
}

// sessionListResponse is the paginated body of GET /sessions and GET /users/me/sessions.
type sessionListResponse struct {
	TotalResults int                `json:"totalResults"`
	StartIndex   int                `json:"startIndex"`
	Count        int                `json:"count"`
	Sessions     []sessionResponse  `json:"sessions"`
	Links        []tidservices.Link `json:"links"`
}

// sessionRevocationResponse is the body of the DELETE /sessions and DELETE /users/me/sessions routes: the
// sessions the call ended.
type sessionRevocationResponse struct {
	Sessions []sessionResponse `json:"sessions"`
}

// participantDisplay is a participant's category, name and logo, shown with the session.
type participantDisplay struct {
	category providers.EntityCategory
	name     string
	logoURL  string
}

// subjectDisplay is the type of a session's subject, a user or an agent, and its display name, shown with the
// session.
type subjectDisplay struct {
	category providers.EntityCategory
	name     string
}

// sessionFilter is the query parameter a session listing or revocation is filtered by: param names it and id is
// its value.
type sessionFilter struct {
	param string
	id    string
	// category is the kind of subject a userId or agentId filter names, and empty for an appId filter.
	category providers.EntityCategory
}
