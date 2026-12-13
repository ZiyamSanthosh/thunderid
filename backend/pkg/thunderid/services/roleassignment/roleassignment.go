// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package roleassignment is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package roleassignment

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services/revocation"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/role"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages who holds which roles.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	AddAssigneeToExistingRoles(
		ctx context.Context,
		assignment role.RoleAssignment,
		roleIDs []string,
	) *common.ServiceError
	AddAssigneesToRoles(ctx context.Context, assignments []role.RoleAssignment, roleIDs []string) *common.ServiceError
	AddAssignments(ctx context.Context, id string, ouID string, assignments []role.RoleAssignment) *common.ServiceError
	ApplyMandatedAssignments(
		ctx context.Context,
		policyID string,
		assignee role.RoleAssignment,
		desired map[string][]string,
	) ([]sharing.Revocation, *common.ServiceError)
	DeleteAssignmentsInOU(ctx context.Context, id string, ouID string) ([]string, error)
	FilterRolesAssignableInOU(ctx context.Context, ouID string, roleIDs []string) ([]string, *common.ServiceError)
	GetDirectAssignment(
		ctx context.Context,
		id string,
		ouID string,
		assigneeID string,
	) (*role.RoleAssignmentWithDisplay, *common.ServiceError)
	GetDirectRoleIDs(ctx context.Context, assigneeID string, ouID string) ([]string, *common.ServiceError)
	GetMandateRemovalRevocationTarget(
		ctx context.Context,
		id string,
		ouID string,
		assigneeID string,
	) (*revocation.AccessRevocationTarget, *common.ServiceError)
	GetRoleAssignments(
		ctx context.Context,
		id string,
		ouID string,
		limit int,
		offset int,
		includeDisplay bool,
	) (*role.AssignmentList, *common.ServiceError)
	GetRoleAssignmentsByType(
		ctx context.Context,
		id string,
		ouID string,
		limit int,
		offset int,
		includeDisplay bool,
		assigneeType string,
	) (*role.AssignmentList, *common.ServiceError)
	HasGroupRoleAssignments(ctx context.Context, groupID string) (bool, *common.ServiceError)
	IsDeclarativeOnly() bool
	ListAssignableRoles(ctx context.Context, ouID string) ([]role.Role, *common.ServiceError)
	RemoveAssignments(
		ctx context.Context,
		id string,
		ouID string,
		assignments []role.RoleAssignment,
	) *common.ServiceError
	RemoveMandatedAssignments(ctx context.Context, policyID string) ([]sharing.Revocation, *common.ServiceError)
	ResolveAssignmentOUs(
		ctx context.Context,
		assignments []role.RoleAssignment,
	) ([]role.RoleAssignment, *common.ServiceError)
	ValidateRemoveAssignment(
		ctx context.Context,
		id string,
		ouID string,
		assigneeID string,
	) (*revocation.AccessRevocationTarget, *common.ServiceError)
}
