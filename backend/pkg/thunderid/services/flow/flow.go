// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package flow is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package flow

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages flow definitions.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CheckFlowAccess(ctx context.Context, flowID string, ouID string, write bool) *common.ServiceError
	CreateFlow(ctx context.Context, flowDef *FlowDefinition) (*providers.CompleteFlowDefinition, *common.ServiceError)
	CreateSharingPolicy(
		ctx context.Context,
		flowID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	DeleteFlow(ctx context.Context, flowID string) *common.ServiceError
	DeleteSharingPolicy(ctx context.Context, flowID string, policyID string) *common.ServiceError
	GetEffectiveVariableValues(
		ctx context.Context,
		flowID string,
		app providers.Application,
		ouID string,
	) (map[string]string, *common.ServiceError)
	GetFlow(ctx context.Context, flowID string) (*providers.CompleteFlowDefinition, *common.ServiceError)
	GetFlowByHandle(
		ctx context.Context,
		handle string,
		flowType providers.FlowType,
	) (*providers.CompleteFlowDefinition, *common.ServiceError)
	GetFlowForOU(ctx context.Context, flowID string, ouID string) (*FlowView, *common.ServiceError)
	GetFlowOverlayRules(ctx context.Context, flowID string, ouID string) (sharing.ResolvedOverlay, *common.ServiceError)
	GetFlowUsages(ctx context.Context, flowID string) (*services.DependenciesResponse, *common.ServiceError)
	GetFlowVersion(ctx context.Context, flowID string, version int) (*FlowVersion, *common.ServiceError)
	GetFlowView(ctx context.Context, flowID string) (*FlowView, *common.ServiceError)
	GetReachableCallTargets(ctx context.Context, flowID string) ([]CallTarget, *common.ServiceError)
	GetSharingPolicy(ctx context.Context, flowID string, policyID string) (sharing.Policy, *common.ServiceError)
	GetSystemFlow(ctx context.Context, handle string) (*providers.CompleteFlowDefinition, *common.ServiceError)
	GetVariables(ctx context.Context, flowID string, ouID string) (*VariablesResponse, *common.ServiceError)
	IsFlowVisible(ctx context.Context, flowID string, ouID string) (bool, *common.ServiceError)
	IsValidFlow(ctx context.Context, flowID string, flowType providers.FlowType) (bool, *common.ServiceError)
	ListFlowVersions(ctx context.Context, flowID string) (*FlowVersionListResponse, *common.ServiceError)
	ListFlows(
		ctx context.Context,
		limit int,
		offset int,
		flowType providers.FlowType,
	) (*FlowListResponse, *common.ServiceError)
	ListFlowsByProject(
		ctx context.Context,
		projectID string,
		ouID string,
		flowType providers.FlowType,
		limit int,
		offset int,
	) (*FlowListResponse, *common.ServiceError)
	ListFlowsForOU(
		ctx context.Context,
		ouID string,
		flowType providers.FlowType,
		limit int,
		offset int,
	) (*FlowListResponse, *common.ServiceError)
	ListSharingPolicies(
		ctx context.Context,
		flowID string,
		limit int,
		offset int,
	) (sharing.PolicyList, *common.ServiceError)
	ResolveEffectiveFlowID(
		ctx context.Context,
		overriddenFlowID string,
		ouID string,
		flowType providers.FlowType,
	) (string, *common.ServiceError)
	ResolveFlowOU(ctx context.Context, flowDef *FlowDefinition) *common.ServiceError
	RestoreFlowVersion(
		ctx context.Context,
		flowID string,
		version int,
	) (*providers.CompleteFlowDefinition, *common.ServiceError)
	SetVariables(
		ctx context.Context,
		flowID string,
		ouID string,
		req SetVariablesRequest,
	) (*VariablesResponse, *common.ServiceError)
	UpdateFlow(
		ctx context.Context,
		flowID string,
		flowDef *FlowDefinition,
	) (*providers.CompleteFlowDefinition, *common.ServiceError)
	UpdateFlowWithSharing(
		ctx context.Context,
		flowID string,
		flowDef *FlowDefinition,
		policies []sharing.PolicyRequest,
	) (*providers.CompleteFlowDefinition, *common.ServiceError)
	UpdateSharingPolicy(
		ctx context.Context,
		flowID string,
		policyID string,
		req sharing.PolicyRequest,
	) (sharing.Policy, *common.ServiceError)
	ValidateSharingPolicies(ctx context.Context, flowID string, policies []sharing.PolicyRequest) *common.ServiceError
}
