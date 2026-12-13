// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package model

// ApplicationArtifactProfile describes the artifacts an application issues: the OAuth client they
// carry, and the longest any of them can live. It is a fact about the application rather than a plan
// for one operation on it. A revocation is one consumer, which sizes a deny-list row from the lifetime.
type ApplicationArtifactProfile struct {
	// ClientKey is the application's OAuth client id, the value already-issued artifacts carry. It is
	// empty for an application with no OAuth component, which issues no artifacts.
	ClientKey string
	// MaxLifetimeSeconds is the longest an artifact issued to this client can remain valid. Zero means
	// the application states no opinion, leaving a consumer on its own configured default.
	MaxLifetimeSeconds int64
}

// RegenerateClientSecretOutput is what the regenerate_application_secret tool returns.
type RegenerateClientSecretOutput struct {
	ClientSecret string `json:"clientSecret" jsonschema:"The new client secret"`
	// RevocationIncomplete is set when the tokens issued while the secret was replaced may not be revoked;
	// regenerating again revokes them.
	RevocationIncomplete bool   `json:"revocationIncomplete,omitempty" jsonschema:"Revoking recent tokens failed"`
	Notice               string `json:"notice" jsonschema:"How to handle the new client secret"`
}
