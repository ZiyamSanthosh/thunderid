// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package group is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package group

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages groups and their members.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	AddGroupMembers(ctx context.Context, groupID string, members []Member) (*Group, *common.ServiceError)
	AddMemberToExistingGroups(ctx context.Context, member Member, groupIDs []string) *common.ServiceError
	AddMembersToGroups(ctx context.Context, members []Member, groupIDs []string) *common.ServiceError
	CreateGroup(ctx context.Context, request CreateGroupRequest) (*Group, *common.ServiceError)
	CreateGroupByPath(
		ctx context.Context,
		handlePath string,
		request CreateGroupByPathRequest,
	) (*Group, *common.ServiceError)
	DeleteGroup(ctx context.Context, groupID string) *common.ServiceError
	GetDirectGroupMember(ctx context.Context, groupID string, memberID string) (*Member, *common.ServiceError)
	GetGroup(ctx context.Context, groupID string, includeDisplay bool) (*Group, *common.ServiceError)
	GetGroupList(
		ctx context.Context,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*GroupListResponse, *common.ServiceError)
	GetGroupListByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*GroupListResponse, *common.ServiceError)
	GetGroupMembers(
		ctx context.Context,
		groupID string,
		limit int,
		offset int,
		includeDisplay bool,
	) (*MemberListResponse, *common.ServiceError)
	GetGroupsByIDs(ctx context.Context, groupIDs []string) (map[string]*Group, *common.ServiceError)
	GetGroupsByNames(ctx context.Context, names []string, ouID string) (map[string][]*Group, *common.ServiceError)
	GetGroupsByPath(
		ctx context.Context,
		handlePath string,
		limit int,
		offset int,
		includeDisplay bool,
	) (*GroupListResponse, *common.ServiceError)
	GetMemberGroupIDs(ctx context.Context, member Member) ([]string, *common.ServiceError)
	GetTransitiveAncestorGroups(ctx context.Context, groupID string) ([]string, *common.ServiceError)
	GetTransitiveMemberEntities(ctx context.Context, groupID string) ([]string, *common.ServiceError)
	IsDeclarativeOnly() bool
	RemoveGroupMembers(ctx context.Context, groupID string, members []Member) (*Group, *common.ServiceError)
	UpdateGroup(ctx context.Context, groupID string, request UpdateGroupRequest) (*Group, *common.ServiceError)
	ValidateDeleteGroup(ctx context.Context, groupID string) *common.ServiceError
	ValidateGroupIDs(ctx context.Context, groupIDs []string) *common.ServiceError
	ValidateRemoveGroupMembers(ctx context.Context, groupID string, members []Member) *common.ServiceError
}
