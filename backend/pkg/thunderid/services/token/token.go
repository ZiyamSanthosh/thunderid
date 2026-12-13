// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package token is the public API for validating, introspecting and revoking the tokens ThunderID issues.
package token

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service validates, introspects and revokes the tokens ThunderID issues, through the same checks as its
// OAuth endpoints. Every method accepts only trusted host code: call it with thunderid.AsSystem(ctx).
// A revocation takes effect at once for validation and introspection; the management API checks a
// revocation cache that syncs every token_revocation.sync_interval_seconds, so it sees it within that time.
type Service interface {
	// ValidateAccessToken validates an access token's signature, issuer, expiry and revocation state and
	// returns its claims.
	ValidateAccessToken(ctx context.Context, token string) (*AccessTokenClaims, *common.ServiceError)
	// IntrospectToken returns the RFC 7662 introspection response for a token. An invalid, expired or
	// revoked token yields an inactive response, not an error.
	IntrospectToken(ctx context.Context, token, tokenTypeHint string) (*IntrospectResponse, *common.ServiceError)
	// RevokeToken revokes an access or refresh token. An invalid or unknown token is a successful no-op.
	RevokeToken(ctx context.Context, token string) *common.ServiceError
	// RevokeTokenFamily revokes every token that carries the token family identifier (the tfid claim).
	RevokeTokenFamily(ctx context.Context, tokenFamilyID string) *common.ServiceError
	// RevokeUserTokens revokes every token issued to the user before now; later sign-ins are unaffected.
	RevokeUserTokens(ctx context.Context, userID string) *common.ServiceError
}
