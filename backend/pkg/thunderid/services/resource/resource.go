// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package resource is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package resource

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services/revocation"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages resource servers, their resources and actions.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateAction(
		ctx context.Context,
		resourceServerID string,
		resourceID *string,
		action providers.Action,
	) (*providers.Action, *common.ServiceError)
	CreateResource(
		ctx context.Context,
		resourceServerID string,
		res providers.Resource,
	) (*providers.Resource, *common.ServiceError)
	CreateResourceServer(
		ctx context.Context,
		rs providers.ResourceServer,
	) (*providers.ResourceServer, *common.ServiceError)
	CreateSharingPolicy(
		ctx context.Context,
		resourceServerID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	DeleteAction(ctx context.Context, resourceServerID string, resourceID *string, id string) *common.ServiceError
	DeleteResource(ctx context.Context, resourceServerID string, id string) *common.ServiceError
	DeleteResourceServer(ctx context.Context, id string) *common.ServiceError
	DeleteSharingPolicy(ctx context.Context, resourceServerID string, policyID string) *common.ServiceError
	GetAction(
		ctx context.Context,
		resourceServerID string,
		resourceID *string,
		id string,
	) (*providers.Action, *common.ServiceError)
	GetActionList(
		ctx context.Context,
		resourceServerID string,
		resourceID *string,
		kind providers.ActionKind,
		limit int,
		offset int,
	) (*ActionList, *common.ServiceError)
	GetAllResourceList(ctx context.Context, resourceServerID string) ([]providers.Resource, *common.ServiceError)
	GetDeclaredPermissions(
		ctx context.Context,
		resourceServerID string,
		roots []string,
	) ([]string, *common.ServiceError)
	GetResource(ctx context.Context, resourceServerID string, id string) (*providers.Resource, *common.ServiceError)
	GetResourceList(
		ctx context.Context,
		resourceServerID string,
		parentID *string,
		limit int,
		offset int,
	) (*ResourceList, *common.ServiceError)
	GetResourceServer(ctx context.Context, id string) (*providers.ResourceServer, *common.ServiceError)
	GetResourceServerByIdentifier(
		ctx context.Context,
		identifier string,
	) (*providers.ResourceServer, *common.ServiceError)
	GetResourceServerList(ctx context.Context, limit int, offset int) (*ResourceServerList, *common.ServiceError)
	GetResourceServerListByOUID(
		ctx context.Context,
		ouID string,
		limit int,
		offset int,
	) (*ResourceServerList, *common.ServiceError)
	GetResourceServerListByProject(
		ctx context.Context,
		projectID string,
		ouID string,
		limit int,
		offset int,
	) (*ResourceServerList, *common.ServiceError)
	GetSharingPolicy(
		ctx context.Context,
		resourceServerID string,
		policyID string,
	) (sharing.Policy, *common.ServiceError)
	IsResourceServerAvailableInOU(
		ctx context.Context,
		resourceServerID string,
		ouID string,
	) (bool, *common.ServiceError)
	IsResourceServerDeclarative(id string) bool
	ListSharingPolicies(
		ctx context.Context,
		resourceServerID string,
		limit int,
		offset int,
	) (sharing.PolicyList, *common.ServiceError)
	ResolveResourceServerOUHandle(ctx context.Context, rs *providers.ResourceServer) *common.ServiceError
	ResolveSharingOverlay(
		ctx context.Context,
		resourceServerID string,
		ouID string,
	) (sharing.ResolvedOverlay, *common.ServiceError)
	UpdateAction(
		ctx context.Context,
		resourceServerID string,
		resourceID *string,
		id string,
		action providers.Action,
	) (*providers.Action, *common.ServiceError)
	UpdateResource(
		ctx context.Context,
		resourceServerID string,
		id string,
		res providers.Resource,
	) (*providers.Resource, *common.ServiceError)
	UpdateResourceServer(
		ctx context.Context,
		id string,
		rs providers.ResourceServer,
	) (*providers.ResourceServer, *common.ServiceError)
	UpdateSharingPolicy(
		ctx context.Context,
		resourceServerID string,
		policyID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	ValidateDeleteAction(
		ctx context.Context,
		resourceServerID string,
		resourceID *string,
		id string,
	) (*revocation.AccessRevocationTarget, *common.ServiceError)
	ValidatePermissions(
		ctx context.Context,
		resourceServerID string,
		permissions []string,
	) ([]string, *common.ServiceError)
	ValidatePermissionsInOU(
		ctx context.Context,
		resourceServerID string,
		ouID string,
		permissions []string,
	) ([]string, *common.ServiceError)
}
