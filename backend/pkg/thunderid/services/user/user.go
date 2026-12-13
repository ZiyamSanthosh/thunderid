// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package user is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package user

import (
	"context"
	"encoding/json/jsontext"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/entitytype"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages users.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateSharingPolicy(
		ctx context.Context,
		userID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	CreateUser(ctx context.Context, user *providers.User) (*providers.User, *common.ServiceError)
	CreateUserByPath(
		ctx context.Context,
		handlePath string,
		request CreateUserByPathRequest,
	) (*providers.User, *common.ServiceError)
	DeleteSharingPolicy(ctx context.Context, userID string, policyID string) *common.ServiceError
	DeleteUser(ctx context.Context, userID string) *common.ServiceError
	GetAccessibleOrganizationUnits(
		ctx context.Context,
		scope string,
		limit int,
		offset int,
	) (*AccessibleOrganizationUnitListResponse, *common.ServiceError)
	GetSharingPolicy(ctx context.Context, userID string, policyID string) (sharing.Policy, *common.ServiceError)
	GetUser(ctx context.Context, userID string, includeDisplay bool) (*providers.User, *common.ServiceError)
	GetUserGroups(
		ctx context.Context,
		userID string,
		limit int,
		offset int,
	) (*UserGroupListResponse, *common.ServiceError)
	GetUserInOU(
		ctx context.Context,
		userID string,
		ouID string,
		includeDisplay bool,
	) (*providers.User, *common.ServiceError)
	GetUserList(
		ctx context.Context,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*UserListResponse, *common.ServiceError)
	GetUserListByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*UserListResponse, *common.ServiceError)
	GetUserMetadata(ctx context.Context, userID string) (*entitytype.EntityType, *common.ServiceError)
	GetUserOrganizationUnits(
		ctx context.Context,
		userID string,
		limit int,
		offset int,
	) (*UserOrganizationUnitListResponse, *common.ServiceError)
	GetUserUsages(ctx context.Context, userID string) (*services.DependenciesResponse, *common.ServiceError)
	GetUsersByPath(
		ctx context.Context,
		handlePath string,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*UserListResponse, *common.ServiceError)
	IsUserCredentialUnchangedSince(ctx context.Context, userID string, marker string) (bool, *common.ServiceError)
	ListSharingPolicies(
		ctx context.Context,
		userID string,
		limit int,
		offset int,
	) (sharing.PolicyList, *common.ServiceError)
	RemoveUserCredential(ctx context.Context, userID string, credentialType string) (string, *common.ServiceError)
	ResolveSharingOverlay(
		ctx context.Context,
		userID string,
		ouID string,
	) (sharing.ResolvedOverlay, *common.ServiceError)
	ResolveUserOUHandle(ctx context.Context, user *providers.User) *common.ServiceError
	UpdateSelfUserAttributes(ctx context.Context, attributes jsontext.Value) (*providers.User, *common.ServiceError)
	UpdateSelfUserCredential(ctx context.Context, request UpdateSelfUserCredentialRequest) *common.ServiceError
	UpdateSharingPolicy(
		ctx context.Context,
		userID string,
		policyID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	UpdateUser(ctx context.Context, userID string, user *providers.User) (*providers.User, *common.ServiceError)
	UpdateUserAttributes(
		ctx context.Context,
		userID string,
		attributes jsontext.Value,
	) (*providers.User, *common.ServiceError)
	UpdateUserCredentials(ctx context.Context, userID string, credentials jsontext.Value) *common.ServiceError
	ValidateRemoveUserCredential(ctx context.Context, userID string, credentialType string) *common.ServiceError
}
