// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package authzdetail is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package authzdetail

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages authorization detail types.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateAuthorizationDetailType(
		ctx context.Context,
		t providers.AuthorizationDetailType,
	) (*providers.AuthorizationDetailType, *common.ServiceError)
	DeleteAuthorizationDetailType(ctx context.Context, id string) *common.ServiceError
	GetAuthorizationDetailType(
		ctx context.Context,
		id string,
	) (*providers.AuthorizationDetailType, *common.ServiceError)
	GetAuthorizationDetailTypeByValue(
		ctx context.Context,
		value string,
	) (*providers.AuthorizationDetailType, *common.ServiceError)
	IsAuthorizationDetailTypeDeclarative(ctx context.Context, id string) (bool, *common.ServiceError)
	ListAllAuthorizationDetailTypes(ctx context.Context) ([]providers.AuthorizationDetailType, *common.ServiceError)
	ListAuthorizationDetailTypes(
		ctx context.Context,
		limit int,
		offset int,
	) (*AuthorizationDetailTypePage, *common.ServiceError)
	ListAuthorizationDetailTypesByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
	) (*AuthorizationDetailTypePage, *common.ServiceError)
	UpdateAuthorizationDetailType(
		ctx context.Context,
		id string,
		t providers.AuthorizationDetailType,
	) (*providers.AuthorizationDetailType, *common.ServiceError)
	ValidateAuthorizationDetailType(ctx context.Context, t providers.AuthorizationDetailType) *common.ServiceError
}
