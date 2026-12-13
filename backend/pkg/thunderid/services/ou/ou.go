// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package ou is the public interface to ThunderID's organization unit service. Get the running service
// from a ThunderID instance with Instance.OrganizationUnits. ThunderID uses these types internally too.
package ou

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages organization units.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateOrganizationUnit(
		ctx context.Context,
		request OrganizationUnitRequestWithID,
	) (OrganizationUnit, *common.ServiceError)
	DeleteOrganizationUnit(ctx context.Context, id string) *common.ServiceError
	DeleteOrganizationUnitByPath(ctx context.Context, handlePath string) *common.ServiceError
	GetOrganizationUnit(ctx context.Context, id string) (OrganizationUnit, *common.ServiceError)
	GetOrganizationUnitByPath(ctx context.Context, handlePath string) (OrganizationUnit, *common.ServiceError)
	GetOrganizationUnitChildren(
		ctx context.Context,
		id string,
		limit int,
		offset int,
		f *common.FilterGroup,
	) (*OrganizationUnitListResponse, *common.ServiceError)
	GetOrganizationUnitChildrenByPath(
		ctx context.Context,
		handlePath string,
		limit int,
		offset int,
		f *common.FilterGroup,
	) (*OrganizationUnitListResponse, *common.ServiceError)
	GetOrganizationUnitGroups(
		ctx context.Context,
		id string,
		limit int,
		offset int,
	) (*GroupListResponse, *common.ServiceError)
	GetOrganizationUnitGroupsByPath(
		ctx context.Context,
		handlePath string,
		limit int,
		offset int,
	) (*GroupListResponse, *common.ServiceError)
	GetOrganizationUnitHandlesByIDs(ctx context.Context, ids []string) (map[string]string, *common.ServiceError)
	GetOrganizationUnitList(
		ctx context.Context,
		limit int,
		offset int,
		f *common.FilterGroup,
	) (*OrganizationUnitListResponse, *common.ServiceError)
	GetOrganizationUnitListByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
		f *common.FilterGroup,
	) (*OrganizationUnitListResponse, *common.ServiceError)
	GetOrganizationUnitPlacementList(
		ctx context.Context,
		projectID string,
		withinOUID string,
		limit int,
		offset int,
	) (*OrganizationUnitListResponse, *common.ServiceError)
	GetOrganizationUnitProjectID(ctx context.Context, id string) (string, *common.ServiceError)
	GetOrganizationUnitRoles(
		ctx context.Context,
		id string,
		limit int,
		offset int,
	) (*RoleListResponse, *common.ServiceError)
	GetOrganizationUnitRolesByPath(
		ctx context.Context,
		handlePath string,
		limit int,
		offset int,
	) (*RoleListResponse, *common.ServiceError)
	GetOrganizationUnitUsers(
		ctx context.Context,
		id string,
		limit int,
		offset int,
		includeDisplay bool,
	) (*UserListResponse, *common.ServiceError)
	GetOrganizationUnitUsersByPath(
		ctx context.Context,
		handlePath string,
		limit int,
		offset int,
		includeDisplay bool,
	) (*UserListResponse, *common.ServiceError)
	GetSystemOUID(ctx context.Context) (string, *common.ServiceError)
	IsOrganizationUnitDeclarative(ctx context.Context, id string) bool
	IsOrganizationUnitExists(ctx context.Context, id string) (bool, *common.ServiceError)
	IsParent(ctx context.Context, parentID string, childID string) (bool, *common.ServiceError)
	ResolveOwner(ctx context.Context, ouID string, ouHandle string, errs OwnerErrors) (string, *common.ServiceError)
	ResolveOwnerForUpdate(
		ctx context.Context,
		requestedID string,
		requestedHandle string,
		currentID string,
		errs OwnerErrors,
	) (string, *common.ServiceError)
	UpdateOrganizationUnit(
		ctx context.Context,
		id string,
		request OrganizationUnitRequestWithID,
	) (OrganizationUnit, *common.ServiceError)
	UpdateOrganizationUnitByPath(
		ctx context.Context,
		handlePath string,
		request OrganizationUnitRequestWithID,
	) (OrganizationUnit, *common.ServiceError)
}
