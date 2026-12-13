// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package tokenmgt validates, introspects and revokes tokens for trusted in-process callers.
package tokenmgt

import (
	"context"
	"time"

	"github.com/thunder-id/thunderid/internal/oauth/oauth2/introspect"
	"github.com/thunder-id/thunderid/internal/oauth/oauth2/revocation"
	"github.com/thunder-id/thunderid/internal/oauth/oauth2/tokenservice"
	"github.com/thunder-id/thunderid/internal/system/log"
	"github.com/thunder-id/thunderid/internal/system/security"
	tidtoken "github.com/thunder-id/thunderid/pkg/thunderid/services/token"
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// TokenMgtServiceInterface validates, introspects and revokes tokens. Every method accepts only a system
// caller.
type TokenMgtServiceInterface interface {
	ValidateAccessToken(ctx context.Context, token string) (*tidtoken.AccessTokenClaims, *tidcommon.ServiceError)
	IntrospectToken(
		ctx context.Context, token, tokenTypeHint string,
	) (*tidtoken.IntrospectResponse, *tidcommon.ServiceError)
	RevokeToken(ctx context.Context, token string) *tidcommon.ServiceError
	RevokeTokenFamily(ctx context.Context, tokenFamilyID string) *tidcommon.ServiceError
	RevokeUserTokens(ctx context.Context, userID string) *tidcommon.ServiceError
}

// tokenMgtService delegates to the token validator, introspection and revocation services the OAuth
// endpoints use, so every check those endpoints run also applies here.
type tokenMgtService struct {
	tokenValidator tokenservice.TokenValidatorInterface
	introspection  introspect.TokenIntrospectionServiceInterface
	revocationSvc  revocation.RevocationServiceInterface
	logger         *log.Logger
}

// newTokenMgtService creates a token management service.
func newTokenMgtService(
	tokenValidator tokenservice.TokenValidatorInterface,
	introspection introspect.TokenIntrospectionServiceInterface,
	revocationSvc revocation.RevocationServiceInterface,
) TokenMgtServiceInterface {
	return &tokenMgtService{
		tokenValidator: tokenValidator,
		introspection:  introspection,
		revocationSvc:  revocationSvc,
		logger:         log.GetLogger().With(log.String(log.LoggerKeyComponentName, "TokenMgtService")),
	}
}

// ValidateAccessToken validates an access token's signature, issuer, expiry and revocation state and returns
// its claims.
func (s *tokenMgtService) ValidateAccessToken(
	ctx context.Context, token string,
) (*tidtoken.AccessTokenClaims, *tidcommon.ServiceError) {
	if svcErr := s.checkRequest(ctx, "token", token); svcErr != nil {
		return nil, svcErr
	}
	claims, err := s.tokenValidator.ValidateAccessToken(ctx, token)
	if err != nil {
		s.logger.Debug(ctx, "Access token failed validation", log.Error(err))
		return nil, &ErrorInvalidToken
	}
	return claims, nil
}

// IntrospectToken returns the RFC 7662 introspection response for a token. An invalid, expired or revoked
// token yields an inactive response, not an error.
func (s *tokenMgtService) IntrospectToken(
	ctx context.Context, token, tokenTypeHint string,
) (*tidtoken.IntrospectResponse, *tidcommon.ServiceError) {
	if svcErr := s.checkRequest(ctx, "token", token); svcErr != nil {
		return nil, svcErr
	}
	response, err := s.introspection.IntrospectToken(ctx, token, tokenTypeHint)
	if err != nil {
		s.logger.Error(ctx, "Failed to introspect token", log.Error(err))
		return nil, &tidcommon.InternalServerError
	}
	return response, nil
}

// RevokeToken revokes an access or refresh token, and its token family when the deployment revokes families
// on explicit revocation. An invalid or unknown token is a successful no-op, as at the revocation endpoint.
func (s *tokenMgtService) RevokeToken(ctx context.Context, token string) *tidcommon.ServiceError {
	if svcErr := s.checkRequest(ctx, "token", token); svcErr != nil {
		return svcErr
	}
	// A system caller owns no client, so the client ownership check does not apply.
	if _, err := s.revocationSvc.RevokeToken(ctx, token, "", ""); err != nil {
		s.logger.Error(ctx, "Failed to revoke token", log.Error(err))
		return &tidcommon.InternalServerError
	}
	return nil
}

// RevokeTokenFamily revokes every access and refresh token that carries the token family identifier.
func (s *tokenMgtService) RevokeTokenFamily(ctx context.Context, tokenFamilyID string) *tidcommon.ServiceError {
	if svcErr := s.checkRequest(ctx, "token family identifier", tokenFamilyID); svcErr != nil {
		return svcErr
	}
	if err := s.revocationSvc.RevokeTokenFamily(ctx, tokenFamilyID,
		revocation.RevocationReasonExplicitTokenFamily); err != nil {
		s.logger.Error(ctx, "Failed to revoke token family", log.Error(err))
		return &tidcommon.InternalServerError
	}
	return nil
}

// RevokeUserTokens revokes every token issued to the user before now. Tokens issued after the call stay
// valid, so the user can sign in again.
func (s *tokenMgtService) RevokeUserTokens(ctx context.Context, userID string) *tidcommon.ServiceError {
	if svcErr := s.checkRequest(ctx, "user identifier", userID); svcErr != nil {
		return svcErr
	}
	return s.revocationSvc.RevokeCriteriaBatch(ctx, []revocation.CriteriaRevocation{{
		Criterion: revocation.Criterion{Type: revocation.CriterionTypeSubject, Value: userID},
		Mode:      revocation.RevocationModeBeforeAction,
		Cutoff:    time.Now().UTC(),
		Reason:    revocation.RevocationReasonExplicitSubject,
	}})
}

// checkRequest refuses a caller that is not the system and an empty required value.
func (s *tokenMgtService) checkRequest(ctx context.Context, field, value string) *tidcommon.ServiceError {
	if !security.IsRuntimeContext(ctx) {
		return &tidcommon.ErrorUnauthorized
	}
	if value == "" {
		return ErrorInvalidRequest.WithParams(map[string]string{"field": field})
	}
	return nil
}
