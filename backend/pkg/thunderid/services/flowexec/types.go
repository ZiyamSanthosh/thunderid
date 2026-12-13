// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package flowexec

import (
	"time"

	"github.com/thunder-id/thunderid/pkg/thunderid/services/flow"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// FlowStep represents the outcome of a individual flow step
type FlowStep struct {
	ExecutionID    string
	Type           flow.FlowStepType
	Status         providers.FlowStatus
	ChallengeToken string
	Data           FlowData
	Assertion      string
	ErrorAssertion string
	Error          *common.ServiceError

	// SSOHandleOut / SSOFlowID carry an SSO session handle minted or reused during this step, and the flow
	// it belongs to, back to the transport layer (the handler). They are not part of the JSON response body.
	SSOHandleOut string
	SSOFlowID    string
	// SSOHandleReused marks SSOHandleOut as the handle the request presented.
	SSOHandleReused bool
	// SSOHandleExpiresAt is when SSOHandleOut's session ends, zero when unknown.
	SSOHandleExpiresAt time.Time
	// SSOClearFlowID carries the flow id whose per-flow SSO cookie the transport layer must clear
	// after this step terminated the session (sign-out). Empty when nothing was cleared. Not part of
	// the JSON response body.
	SSOClearFlowID string
	// SessionData and ClearedSessions are the SSO sessions this step started or reused and ended, in the
	// shape the response body returns them to a caller that holds its handles itself.
	SessionData     []IssuedSessionData
	ClearedSessions []string
	// ExpiresAt is when the paused execution expires. Zero when the step did not pause the flow, or the
	// stored context carries no expiry.
	ExpiresAt time.Time
}

// FlowData holds the data returned by a flow execution step
type FlowData struct {
	Inputs         []providers.Input `json:"inputs,omitempty"`
	RedirectURL    string            `json:"redirectURL,omitempty"`
	Actions        []flow.Action     `json:"actions,omitempty"`
	Meta           interface{}       `json:"meta,omitempty"`
	AdditionalData map[string]string `json:"additionalData,omitempty"`
	FieldErrors    []flow.FieldError `json:"fieldErrors,omitempty"`
}

// SessionData is one SSO session handle a caller holds, keyed by the identifier of the flow it belongs
// to, as a browser holds it in a per-flow cookie.
type SessionData struct {
	FlowIdentifier string `json:"flowIdentifier"`
	SessionHandle  string `json:"sessionHandle"`
}

// IssuedSessionData is the SSO session a step started or reused, with how long its handle stays usable.
type IssuedSessionData struct {
	SessionData
	ExpiresIn int64 `json:"expiresIn"`
}

// FlowInitContext represents the context for initiating a new flow with runtime data
type FlowInitContext struct {
	ApplicationID    string
	FlowType         string
	RuntimeData      map[string]string
	InitialInputs    map[string]string
	ExpirySeconds    int64
	InitiatorRequest *providers.InitiatorRequest
}
