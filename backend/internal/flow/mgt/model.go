// Copyright 2025-2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package flowmgt provides flow management data structures.
//
//nolint:lll
package flowmgt

import (
	"github.com/thunder-id/thunderid/internal/system/mcp/tool"
	tidflow "github.com/thunder-id/thunderid/pkg/thunderid/services/flow"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// FlowDefinitionRequest represents the API request body for create/update flow operations.
// ID is intentionally excluded from API payloads.
type FlowDefinitionRequest struct {
	Handle       string                            `json:"handle"                 validate:"required"`
	Name         string                            `json:"name"                   validate:"required"`
	FlowType     providers.FlowType                `json:"flowType"               validate:"required"`
	Interceptors []providers.InterceptorDefinition `json:"interceptors,omitempty"`
	Nodes        []providers.NodeDefinition        `json:"nodes"                  validate:"required"`
	OUID         string                            `json:"ouId,omitempty"`
	ProjectID    string                            `json:"projectId,omitempty"`
}

// RestoreVersionRequest represents a request to restore a specific version.
type RestoreVersionRequest struct {
	Version int `json:"version" validate:"required"`
}

// listFlowsInput represents the input for the list_flows tool.
type listFlowsInput struct {
	tool.PaginationInput
	FlowType  string `json:"flow_type,omitempty"  jsonschema:"Filter by flow type: 'AUTHENTICATION' for login flows or 'REGISTRATION' for signup flows. Omit to see all flows."`
	ProjectID string `json:"project_id,omitempty" jsonschema:"Project ID. Lists only the flows of the project. A project that does not exist has no flows."`
}

// flowListOutput represents the output for list_flows tool.
type flowListOutput struct {
	TotalCount int                           `json:"total_count" jsonschema:"Total number of flows available."`
	Flows      []tidflow.BasicFlowDefinition `json:"flows"       jsonschema:"List of flow definitions."`
}

// getFlowByHandleInput represents the input for get_flow_by_handle tool.
type getFlowByHandleInput struct {
	Handle   string `json:"handle"    jsonschema:"Flow handle to search for."`
	FlowType string `json:"flow_type" jsonschema:"Flow type: 'AUTHENTICATION' or 'REGISTRATION'. Required to uniquely identify the flow."`
}

// updateFlowInput represents the input for update_flow tool.
type updateFlowInput struct {
	ID           string                            `json:"id"                     jsonschema:"The unique identifier of the flow to update. Required."`
	Name         string                            `json:"name"                   jsonschema:"Display name for the flow. Required for PUT."`
	Nodes        []providers.NodeDefinition        `json:"nodes"                  jsonschema:"Array of nodes defining the flow steps. Required for PUT."`
	Interceptors []providers.InterceptorDefinition `json:"interceptors,omitempty" jsonschema:"Optional array of interceptor declarations for cross-cutting concerns."`
}
