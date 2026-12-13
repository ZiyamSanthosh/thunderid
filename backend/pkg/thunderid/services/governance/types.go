// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package governance

import (
	"time"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// LockReason says why an account-wide lock entry exists. Descriptive only; the unlock time decides
// expiry.
type LockReason string

// GovernedEntity is the entity data governance needs to resolve a policy and derive a hold.
type GovernedEntity struct {
	// ID is the entity's identifier.
	ID string
	// Category selects the policy. Category and Type come from the stored entity, never from a caller.
	Category providers.EntityCategory
	Type     string
	// OUID is the entity's organization unit.
	OUID string
	// State is the stored lifecycle state.
	State providers.EntityState
	// Revision is the runtime row's revision at read time, used by conditional writes.
	Revision int64
	// AccessState is the parsed access-state document.
	AccessState AccessState
	// ValidUntil is the UTC RFC 3339 instant the entity's lifespan ends, from its system attributes.
	// Empty when it does not end.
	ValidUntil string
	// ValidUntilErr is set when the stored lifespan end does not read. An access check fails on it, so a
	// corrupt value never admits; a lifecycle operation such as a suspension ignores it.
	ValidUntilErr error
}

// AccessState is an entity's locks, suspension and last login.
type AccessState struct {
	// Lock holds the failure counters and lock entries.
	Lock LockState `json:"lock"`
	// Suspend is set while the entity is suspended. It is written together with the state column, and
	// either one marks the entity suspended.
	Suspend *SuspendState `json:"suspend"`
	// OwnerSuspend is set while the identity's owner, such as the owner of a personal agent, holds it
	// suspended. It is independent of Suspend: either one marks the entity suspended, and lifting one
	// leaves the other.
	OwnerSuspend *OwnerSuspendState `json:"ownerSuspend,omitempty"`
	// CascadeSuspend is set while the identity this one depends on is suspended, such as a personal agent's owner.
	// It is placed and lifted with that identity's suspension, apart from Suspend and OwnerSuspend.
	CascadeSuspend *CascadeSuspendState `json:"cascadeSuspend,omitempty"`
	// LastLoginAt is when access was last granted. A lock clear keeps it.
	LastLoginAt string `json:"lastLoginAt"`
}

// LockState holds the account-wide entry and the per-method entries. A live account entry holds under
// either granularity; method entries are not read under account granularity.
type LockState struct {
	// Account is the account-wide entry, set under account granularity and after an unsuspend.
	Account *LockEntry `json:"account"`
	// AuthenticationMethods holds the per-method entries, keyed by authentication method.
	AuthenticationMethods map[providers.AuthenticationMethod]LockEntry `json:"authenticationMethods"`
}

// SuspendState is the suspension member. Enforcement checks only its presence.
type SuspendState struct {
	// SuspendedAt is when the hold was placed.
	SuspendedAt string `json:"suspendedAt"`
	// OperatorNote is an optional operator note. Returned on management reads, never on a refusal.
	OperatorNote string `json:"operatorNote"`
}

// OwnerSuspendState is the owner's suspension member.
type OwnerSuspendState struct {
	// SuspendedAt is when the owner placed the hold.
	SuspendedAt string `json:"suspendedAt"`
}

// CascadeSuspendState is the cascaded suspension member.
type CascadeSuspendState struct {
	// SuspendedAt is when the hold was placed.
	SuspendedAt string `json:"suspendedAt"`
}

// LockEntry is one entry's stored failure and lock state, whichever member it sits under.
type LockEntry struct {
	// Revision is the runtime row's revision after the increment that returned this entry.
	Revision int64 `json:"-"`
	// FailureCount is the number of failures counted since the counter last reset.
	FailureCount int `json:"failureCount"`
	// LockCount is the number of consecutive lockouts, which selects the lock duration.
	LockCount int `json:"lockCount"`
	// UnlockAt is when the current lock ends, empty if never locked, or permanentUnlockAt.
	UnlockAt string `json:"unlockAt"`
	// LastFailedAt is when the last failure was recorded, empty if none.
	LastFailedAt string `json:"lastFailedAt"`
	// ConsecutiveFailures counts failures since the entry was last cleared. Neither the window nor a
	// lock resets it; only clearing the entry does.
	ConsecutiveFailures int `json:"consecutiveFailures"`
	// Reason is why an account-wide entry exists.
	Reason LockReason `json:"reason"`
}

// AccountHold is the account-wide hold written on unsuspend, in the same write that clears the
// suspension.
type AccountHold struct {
	// UnlockAt is permanentUnlockAt.
	UnlockAt string
	// Reason is descriptive only.
	Reason LockReason
}

// LockEpisode is a new lock computed by the service.
type LockEpisode struct {
	// Duration is the configured duration; zero means the lock does not expire.
	Duration time.Duration
	// LockCount is the new consecutive lockout count.
	LockCount int
	// UnlockAt is when the lock ends, or permanentUnlockAt.
	UnlockAt string
}

// AccessRead is what a management read derives from the access-state document: the effective status
// and the last login time.
type AccessRead struct {
	// Status is the effective status and what produced it.
	Status providers.AccessStatusReport
	// LastLoginAt is when access was last granted, empty when nothing has recorded one.
	LastLoginAt string
}
