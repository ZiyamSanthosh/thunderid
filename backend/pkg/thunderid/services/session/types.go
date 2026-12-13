// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"time"
)

// State represents the lifecycle state of a session.
type State string

const (
	// StateActive indicates the session is live and may back an SSO decision.
	StateActive State = "ACTIVE"
	// StateRevoked indicates the session was explicitly revoked and must not be resumed.
	StateRevoked State = "REVOKED"
	// StateEnded indicates the session ended (e.g. logout) and must not be resumed.
	StateEnded State = "ENDED"
)

// Type is the kind of session.
type Type string

const (
	// TypeSSO is a session a Session node established, which later logins can reuse.
	TypeSSO Type = "SSO"
	// TypeDirect is the session of one login through a flow without a Session node.
	TypeDirect Type = "DIRECT"
)

// Session is the lean, hot-path SSO session entity. It carries only operational fields plus
// authenticated_at (used by the max_age policy check), so the resolve, SSO-check, and
// activity-touch paths never load the durable session context.
//
// The write-once auth-event facts (completed steps + sanitized claim snapshot) live in the
// sibling SessionContext (SESSION_AUTH_CONTEXT, 1:1 by session id), loaded only on the SSO path.
type Session struct {
	// SessionID is the primary key and the session's public identifier: every application in the
	// session receives the same value. Unlike HandleID it is not a credential. It is a UUIDv7, so it
	// carries the session's creation time, and changing what is published would need a migration.
	SessionID string
	// Type is the kind of session. A direct session has no flow execution or handle.
	Type Type
	// SubjectID is the authenticated subject (user) the session belongs to.
	SubjectID string
	// FlowID is the flow this session is grouped under (the SSO group key).
	FlowID string
	// FlowVersion is the flow definition version the session was established at.
	FlowVersion int
	// FlowExecutionID is the id of the flow execution that established this session. It is unique per
	// session (enforced by a DB constraint), so concurrent joins within one execution converge on a
	// single session instead of minting duplicates. It is set once at establishment and never changes
	// on reuse by later executions.
	FlowExecutionID string

	// HandleID is the opaque handle that references this session (the cookie value). It has no
	// expiry of its own; session lifetime is governed by the idle and absolute deadlines.
	HandleID string

	// AuthenticatedAt is when the subject most recently authenticated for this session.
	AuthenticatedAt time.Time
	// CreatedAt is when the session row was created.
	CreatedAt time.Time
	// LastActiveAt is refreshed each time the session backs a flow execution.
	LastActiveAt time.Time

	// IdleExpiresAt slides forward on each activity touch; AbsoluteExpiresAt is fixed at creation.
	// Both are enforced by the resolver, which rejects a session past either deadline.
	IdleExpiresAt     time.Time
	AbsoluteExpiresAt time.Time

	// Properties is the client metadata recorded on the session, stored as JSON in the PROPERTIES column.
	Properties SessionProperties

	// State is the lifecycle state of the session.
	State State
	// Version is the optimistic-lock token, incremented on every successful update.
	Version int
}

// SessionProperties is the client metadata recorded on a session so it can be recognized later. It is
// stored as one JSON document, so a new field needs no schema change.
type SessionProperties struct {
	// UserAgent is the User-Agent of the client that established the session, recorded once at creation.
	UserAgent string `json:"userAgent,omitempty"`
	// CreationIP is the client IP address the session was established from, recorded once at creation.
	CreationIP string `json:"creationIp,omitempty"`
	// LastActiveIP is the client IP address the session was last used from: recorded at creation, and
	// refreshed when a login flow reuses the session or the subject authenticates again inside it.
	LastActiveIP string `json:"lastActiveIp,omitempty"`
}
