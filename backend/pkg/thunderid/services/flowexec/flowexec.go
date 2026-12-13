// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package flowexec is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package flowexec

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services/flow"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service executes flows.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	Execute(
		ctx context.Context,
		appID string,
		executionID string,
		flowType string,
		handle string,
		verbose bool,
		action string,
		inputs map[string]string,
		challengeToken string,
		flowSecret string,
		attestationToken string,
		sessionData []SessionData,
	) (*FlowStep, *common.ServiceError)
	ExecuteByID(
		ctx context.Context,
		flowID string,
		executionID string,
		verbose bool,
		action string,
		inputs map[string]string,
		challengeToken string,
		sessionData []SessionData,
	) (*FlowStep, *common.ServiceError)
	ExecuteSystemFlow(
		ctx context.Context,
		sysCtx *flow.SystemFlowContext,
	) (*flow.SystemFlowResult, *common.ServiceError)
	GetExecutionPosition(ctx context.Context, executionID string) (string, string, *common.ServiceError)
	InitiateAndExecute(ctx context.Context, initContext *FlowInitContext) (*FlowStep, *common.ServiceError)
	InitiateFlow(ctx context.Context, initContext *FlowInitContext) (string, *common.ServiceError)
}
