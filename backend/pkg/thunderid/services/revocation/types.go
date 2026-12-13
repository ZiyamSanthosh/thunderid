// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package revocation holds the access revocation types ThunderID's public role and resource services
// share. ThunderID uses these types internally too.
package revocation

// AccessRevocationTarget names the principals that lose which scopes in an authorization change.
type AccessRevocationTarget struct {
	// EntityIDs are the principals losing the scopes, with groups expanded to their members.
	EntityIDs []string
	Scopes    []AudienceScope
	// AssigneeType is the public type of the principal leaving a role or group, when the change names one.
	AssigneeType string
}

// AudienceScope pairs a permission with the resource server audience that gives it meaning.
type AudienceScope struct {
	// Audience is the resource server identifier.
	Audience string
	Scope    string
	// SubtreeDelimiter marks a subtree rule; empty preserves exact matching.
	SubtreeDelimiter string
}
