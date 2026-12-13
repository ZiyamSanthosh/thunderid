// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package role is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package role

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/revocation"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages roles and their permissions.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateRole(ctx context.Context, role RoleCreationDetail) (*RoleWithPermissionsAndAssignments, *common.ServiceError)
	CreateSharingPolicy(
		ctx context.Context,
		roleID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	DeleteRole(ctx context.Context, id string) *common.ServiceError
	DeleteSharingPolicy(ctx context.Context, roleID string, policyID string) *common.ServiceError
	ExpandHeldDescendants(
		ctx context.Context,
		entityID string,
		groups []string,
		roleIDs []string,
		assignmentOUID string,
		resourceServerID string,
		permissions []string,
	) (map[string][]string, *common.ServiceError)
	GetAllPermissions(
		ctx context.Context,
		entityID string,
		groupIDs []string,
	) (services.PermissionSet, *common.ServiceError)
	GetAuthorizedPermissionsByResourceServer(
		ctx context.Context,
		entityID string,
		groups []string,
		roleIDs []string,
		assignmentOUID string,
		resourceServerID string,
		requestedPermissions []string,
	) ([]string, *common.ServiceError)
	GetRoleInOU(ctx context.Context, id string, ouID string) (*RoleWithPermissions, *common.ServiceError)
	GetRoleList(
		ctx context.Context,
		limit int,
		offset int,
		filters map[string]interface{},
	) (*RoleList, *common.ServiceError)
	GetRoleListByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
		filters map[string]interface{},
	) (*RoleList, *common.ServiceError)
	GetRoleWithPermissions(ctx context.Context, id string) (*RoleWithPermissions, *common.ServiceError)
	GetRolesByIDs(ctx context.Context, ids []string) (map[string]*Role, *common.ServiceError)
	GetRolesByNames(ctx context.Context, names []string, ouID string) (map[string][]*Role, *common.ServiceError)
	GetRolesByPermission(ctx context.Context, resourceServerID string, permission string) ([]Role, *common.ServiceError)
	GetSharingPolicy(ctx context.Context, roleID string, policyID string) (sharing.Policy, *common.ServiceError)
	GetUnshareRevocationTarget(
		ctx context.Context,
		id string,
		ouID string,
	) (*revocation.AccessRevocationTarget, *common.ServiceError)
	GetUsablePermissions(
		ctx context.Context,
		entityID string,
		groupIDs []string,
	) (services.PermissionSet, *common.ServiceError)
	GetUserRoles(
		ctx context.Context,
		entityID string,
		groupIDs []string,
		assignmentOUID string,
	) ([]string, *common.ServiceError)
	IsRoleDeclarative(ctx context.Context, id string) (bool, *common.ServiceError)
	ListSharingPolicies(
		ctx context.Context,
		roleID string,
		limit int,
		offset int,
	) (sharing.PolicyList, *common.ServiceError)
	ResolveRoleOUHandle(ctx context.Context, role *RoleWithPermissionsAndAssignments) *common.ServiceError
	ResolveSharingOverlay(
		ctx context.Context,
		roleID string,
		ouID string,
	) (sharing.ResolvedOverlay, *common.ServiceError)
	UpdateRoleWithPermissions(
		ctx context.Context,
		id string,
		role RoleUpdateDetail,
	) (*RoleWithPermissions, *common.ServiceError)
	UpdateSharingPolicy(
		ctx context.Context,
		roleID string,
		policyID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	ValidateDeleteRole(ctx context.Context, id string) (*revocation.AccessRevocationTarget, *common.ServiceError)
	ValidateGroupDeletion(
		ctx context.Context,
		groupID string,
	) (*revocation.AccessRevocationTarget, *common.ServiceError)
	ValidateGroupMembershipRemoval(
		ctx context.Context,
		groupID string,
		memberID string,
	) (*revocation.AccessRevocationTarget, *common.ServiceError)
	ValidateUpdateRolePermissions(
		ctx context.Context,
		id string,
		permissions []ResourcePermissions,
	) (*revocation.AccessRevocationTarget, *common.ServiceError)
}
