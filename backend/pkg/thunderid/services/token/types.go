// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package token

import (
	"encoding/json"
)

// AccessTokenClaims represents the validated claims from an access token.
type AccessTokenClaims struct {
	Sub       string
	Iss       string
	Aud       []string
	GrantType string
	Scopes    []string
	ClientID  string
	Claims    map[string]interface{}
}

// IntrospectResponse represents the response from the token introspection endpoint
type IntrospectResponse struct {
	Active    bool   `json:"active"`
	Scope     string `json:"scope,omitempty"`
	ClientID  string `json:"client_id,omitempty"`
	Username  string `json:"username,omitempty"`
	TokenType string `json:"token_type,omitempty"`
	Exp       int64  `json:"exp,omitempty"`
	Iat       int64  `json:"iat,omitempty"`
	Nbf       int64  `json:"nbf,omitempty"`
	// AuthTime is the Unix time the subject signed in, from the token's auth_time (RFC 9470 section 6.2).
	AuthTime int64     `json:"auth_time,omitempty"`
	Sub      string    `json:"sub,omitempty"`
	SubType  string    `json:"sub_type,omitempty"`
	Idp      string    `json:"idp,omitempty"`
	Aud      any       `json:"aud,omitempty"`
	Iss      string    `json:"iss,omitempty"`
	Jti      string    `json:"jti,omitempty"`
	Cnf      *CnfClaim `json:"cnf,omitempty"`
	// Act carries the token's RFC 8693 actor claim, including any nested delegation chain.
	Act map[string]interface{} `json:"act,omitempty"`
	// AuthorizationDetails carries the RFC 9396 authorization details of the token.
	AuthorizationDetails json.RawMessage `json:"authorization_details,omitempty"`
}

// CnfClaim represents the confirmation claim. For DPoP-bound tokens this carries
// the JWK SHA-256 thumbprint.
type CnfClaim struct {
	Jkt string `json:"jkt,omitempty"`
}
