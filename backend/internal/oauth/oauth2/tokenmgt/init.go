// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package tokenmgt

import (
	"github.com/thunder-id/thunderid/internal/oauth/oauth2/introspect"
	"github.com/thunder-id/thunderid/internal/oauth/oauth2/revocation"
	"github.com/thunder-id/thunderid/internal/oauth/oauth2/tokenservice"
)

// Initialize returns the token management service, which validates, introspects and revokes tokens for
// in-process callers through the same services the OAuth endpoints use.
func Initialize(
	tokenValidator tokenservice.TokenValidatorInterface,
	revocationSvc revocation.RevocationServiceInterface,
) TokenMgtServiceInterface {
	return newTokenMgtService(tokenValidator, introspect.InitializeService(tokenValidator), revocationSvc)
}
