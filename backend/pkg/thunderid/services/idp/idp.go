// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package idp is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package idp

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages identity providers.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	ApplySchemaAwareDefaults(ctx context.Context, idp *providers.IDPDTO)
	CreateIdentityProvider(ctx context.Context, idp *providers.IDPDTO) (*providers.IDPDTO, *common.ServiceError)
	DeleteIdentityProvider(ctx context.Context, idpID string) *common.ServiceError
	GetIDPUsages(ctx context.Context, idpID string) (*services.DependenciesResponse, *common.ServiceError)
	GetIdentityProvider(ctx context.Context, idpID string) (*providers.IDPDTO, *common.ServiceError)
	GetIdentityProviderByName(ctx context.Context, idpName string) (*providers.IDPDTO, *common.ServiceError)
	GetIdentityProviderList(ctx context.Context) ([]BasicIDPDTO, *common.ServiceError)
	GetIdentityProvidersByProperty(
		ctx context.Context,
		propertyKey string,
		propertyValue string,
	) ([]providers.IDPDTO, *common.ServiceError)
	ResolveDirectAuthorizationTargets(
		ctx context.Context,
		idp *providers.IDPDTO,
		claims map[string]interface{},
	) ([]providers.AuthorizationTarget, []providers.AuthorizationTarget, *common.ServiceError)
	ResolveIdentityProviderOU(ctx context.Context, idp *providers.IDPDTO) *common.ServiceError
	UpdateIdentityProvider(
		ctx context.Context,
		idpID string,
		idp *providers.IDPDTO,
	) (*providers.IDPDTO, *common.ServiceError)
	ValidateAuthorizationRuleMappingTargets(ctx context.Context, idp *providers.IDPDTO) *common.ServiceError
}
