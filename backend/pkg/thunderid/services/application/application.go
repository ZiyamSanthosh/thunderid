// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package application is the public interface to ThunderID's application service. Get the running service
// from a ThunderID instance with Instance.Applications. ThunderID uses these types internally too.
package application

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages applications and their sharing policies.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateApplication(ctx context.Context, app *ApplicationDTO) (*ApplicationDTO, *common.ServiceError)
	GetApplication(ctx context.Context, appID string) (*providers.Application, *common.ServiceError)
	GetApplicationList(
		ctx context.Context,
		filters map[string]interface{},
	) (*ApplicationListResponse, *common.ServiceError)
	GetApplicationListByProject(
		ctx context.Context,
		projectID string,
		filters map[string]interface{},
	) (*ApplicationListResponse, *common.ServiceError)
	GetOAuthApplication(ctx context.Context, clientID string) (*providers.OAuthClient, *common.ServiceError)
	UpdateApplication(
		ctx context.Context,
		appID string,
		app *ApplicationDTO,
	) (*ApplicationDTO, *common.ServiceError)
	DeleteApplication(ctx context.Context, appID string) *common.ServiceError
	RegenerateClientSecret(ctx context.Context, appID string) (*ClientSecretResponse, *common.ServiceError)

	CreateSharingPolicy(
		ctx context.Context,
		appID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	GetSharingPolicy(ctx context.Context, appID, policyID string) (sharing.Policy, *common.ServiceError)
	ListSharingPolicies(
		ctx context.Context,
		appID string,
		limit int,
		offset int,
	) (sharing.PolicyList, *common.ServiceError)
	UpdateSharingPolicy(
		ctx context.Context,
		appID string,
		policyID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	DeleteSharingPolicy(ctx context.Context, appID, policyID string) *common.ServiceError
	ResolveSharingOverlay(ctx context.Context, appID, ouID string) (sharing.ResolvedOverlay, *common.ServiceError)
}
