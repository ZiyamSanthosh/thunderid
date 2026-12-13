// Copyright 2025-2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package flowexec

import (
	"context"

	tidflow "github.com/thunder-id/thunderid/pkg/thunderid/services/flow"
	tidflowexec "github.com/thunder-id/thunderid/pkg/thunderid/services/flowexec"
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// FlowExecServiceInterface defines the interface for flow orchestration and acts as the
// entry point for flow execution.
type FlowExecServiceInterface interface {
	Execute(ctx context.Context, appID, executionID, flowType, handle string, verbose bool,
		action string, inputs map[string]string, challengeToken, flowSecret, attestationToken string,
		sessionData []tidflowexec.SessionData) (*tidflowexec.FlowStep, *tidcommon.ServiceError)
	ExecuteByID(ctx context.Context, flowID, executionID string, verbose bool,
		action string, inputs map[string]string, challengeToken string, sessionData []tidflowexec.SessionData) (
		*tidflowexec.FlowStep, *tidcommon.ServiceError)
	InitiateFlow(ctx context.Context, initContext *tidflowexec.FlowInitContext) (string, *tidcommon.ServiceError)
	InitiateAndExecute(
		ctx context.Context,
		initContext *tidflowexec.FlowInitContext,
	) (*tidflowexec.FlowStep, *tidcommon.ServiceError)
	ExecuteSystemFlow(ctx context.Context, sysCtx *tidflow.SystemFlowContext) (*tidflow.SystemFlowResult,
		*tidcommon.ServiceError)
	GetExecutionPosition(ctx context.Context, executionID string) (string, string, *tidcommon.ServiceError)
}
