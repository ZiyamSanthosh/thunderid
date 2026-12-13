// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

//nolint:lll
package flow

import (
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// FlowStepType defines the type of a step in the flow execution.
type FlowStepType string

const (
	// StepTypeView represents a step in the flow that requires user interaction.
	StepTypeView FlowStepType = "VIEW"
	// StepTypeRedirection represents a step in the flow that redirects the user to another URL.
	StepTypeRedirection FlowStepType = "REDIRECTION"
)

// FieldError represents a single validation rule failure for a specific input field.
type FieldError struct {
	Identifier string `json:"identifier"`
	Message    string `json:"message"`
}

// Action represents an action to be executed in a flow step
type Action struct {
	Ref      string `json:"ref,omitempty"`
	Type     string `json:"type,omitempty"`
	NextNode string `json:"nextNode,omitempty"`
}

// SystemFlowContext is a request to run a system flow.
type SystemFlowContext struct {
	// Handle names the system flow.
	Handle string
	// Inputs are the flow's user inputs.
	Inputs map[string]string
	// RuntimeData seeds what the flow's steps share. It must be what an earlier run of a pre flow
	// returned, unchanged: the post flow that follows a change reads the revocation plan from it.
	RuntimeData map[string]string
}

// SystemFlowResult is the outcome of a system flow that ran to completion.
type SystemFlowResult struct {
	// ExecutionID identifies the run in the logs.
	ExecutionID string
	// RuntimeData is what the run's steps shared, for the caller to hand to the flow that runs after the
	// change.
	RuntimeData map[string]string
}

// FlowDefinition represents the structure of a flow definition.
type FlowDefinition struct {
	ID           string                            `json:"id,omitempty"           yaml:"id,omitempty"           jsonschema:"Optional explicit ID for the flow. When omitted a UUID is generated."`
	Handle       string                            `json:"handle"                                               jsonschema:"Unique identifier for the flow (lowercase, alphanumeric with dashes/underscores). Example: 'basic-login', 'invite-registration'"          validate:"required"`
	Name         string                            `json:"name"                                                 jsonschema:"Display name for the flow. Example: 'Basic Login Flow', 'Invite Registration'"                                                            validate:"required"`
	FlowType     providers.FlowType                `json:"flowType"                                             jsonschema:"Type of flow: 'AUTHENTICATION' for login flows or 'REGISTRATION' for signup flows"                                                        validate:"required"`
	Interceptors []providers.InterceptorDefinition `json:"interceptors,omitempty" yaml:"interceptors,omitempty" jsonschema:"Optional array of interceptor declarations for cross-cutting concerns (e.g., CAPTCHA, rate limiting)."`
	Nodes        []providers.NodeDefinition        `json:"nodes"                                                jsonschema:"Array of nodes defining the flow steps. Must include START and END nodes. Use get_flow on existing flows to see node structure examples." validate:"required"`
	OUID         string                            `json:"ouId,omitempty"         yaml:"ouId,omitempty"         jsonschema:"Organization unit that owns the flow. Required on create unless projectId is given, and cannot be changed afterwards."`
	OUHandle     string                            `json:"-"                      yaml:"-"`
	ProjectID    string                            `json:"projectId,omitempty"    yaml:"projectId,omitempty"    jsonschema:"Project the flow belongs to, required where the deployment serves projects. Without ouId, the flow is placed in the system organization unit; with ouId, the organization unit must belong to the project."`
}

// BasicFlowDefinition represents basic information about a flow definition.
type BasicFlowDefinition struct {
	ID            string             `json:"id"            jsonschema:"Unique identifier of the flow."`
	Handle        string             `json:"handle"        jsonschema:"URL-friendly handle."`
	FlowType      providers.FlowType `json:"flowType"      jsonschema:"Type of flow (AUTHENTICATION or REGISTRATION)."`
	Name          string             `json:"name"          jsonschema:"Display name of the flow."`
	ActiveVersion int                `json:"activeVersion" jsonschema:"Current active version number."`
	CreatedAt     string             `json:"createdAt"     jsonschema:"Creation timestamp."`
	UpdatedAt     string             `json:"updatedAt"     jsonschema:"Last update timestamp."`
	IsReadOnly    bool               `json:"isReadOnly"    jsonschema:"Whether the flow is immutable (declarative)."`
	OUID          string             `json:"ouId"          jsonschema:"Organization unit that owns the flow, or the requested one when the flow was shared with it."`
	IsOwnedByOU   *bool              `json:"isOwnedByOU,omitempty" jsonschema:"With an organization unit in the request: whether it owns the flow. False means the flow was shared with it."`
	ProjectID     string             `json:"projectId,omitempty"   jsonschema:"Project the flow belongs to."`
}

// OwnedFlow is a flow as the organization unit that owns it sees it: the whole definition.
type OwnedFlow struct {
	*providers.CompleteFlowDefinition
	IsOwnedByOU bool `json:"isOwnedByOU"`
}

// SharedFlow is a flow as an organization unit it was shared with sees it: its identity and the variables that apply
// to that organization unit, each resolved for it, and nothing else of the definition.
type SharedFlow struct {
	ID          string                         `json:"id"`
	Handle      string                         `json:"handle"`
	Name        string                         `json:"name"`
	FlowType    providers.FlowType             `json:"flowType"`
	OUID        string                         `json:"ouId"`
	IsOwnedByOU bool                           `json:"isOwnedByOU"`
	IsReadOnly  bool                           `json:"isReadOnly"`
	Variables   []providers.VariableDefinition `json:"variables"`
}

// FlowView is a flow as one organization unit sees it. Exactly one of the two is set.
type FlowView struct {
	Owned  *OwnedFlow
	Shared *SharedFlow
}

// VariablesResponse is the values an organization unit has set for the variables of a flow, keyed by identifier, in
// the variable's own type. A variable it has not set is absent.
type VariablesResponse struct {
	Values map[string]interface{} `json:"values"`
}

// SetVariablesRequest sets the values an organization unit holds for the variables of a flow. It replaces what the
// organization unit held: a variable left out returns to its default, or to the value a sharing policy fixes for it.
type SetVariablesRequest struct {
	OUID   string                 `json:"ouId"`
	Values map[string]interface{} `json:"values"`
}

// FlowListResponse represents a paginated list of flow definitions.
type FlowListResponse struct {
	TotalResults int                   `json:"totalResults" jsonschema:"Total number of flows available."`
	StartIndex   int                   `json:"startIndex"   jsonschema:"Starting index of the current page."`
	Count        int                   `json:"count"        jsonschema:"Number of flows in the current page."`
	Flows        []BasicFlowDefinition `json:"flows"        jsonschema:"List of flow definitions."`
	Links        []Link                `json:"links"        jsonschema:"Pagination links."`
}

// FlowVersion represents a specific version of a flow definition.
type FlowVersion struct {
	ID           string                            `json:"id"`
	Handle       string                            `json:"handle"`
	Name         string                            `json:"name"`
	FlowType     string                            `json:"flowType"`
	Version      int                               `json:"version"`
	IsActive     bool                              `json:"isActive"`
	Interceptors []providers.InterceptorDefinition `json:"interceptors,omitempty"`
	Nodes        []providers.NodeDefinition        `json:"nodes"`
	CreatedAt    string                            `json:"createdAt"`
}

// FlowVersionListResponse represents a list of flow versions.
type FlowVersionListResponse struct {
	TotalVersions int                `json:"totalVersions"`
	Versions      []BasicFlowVersion `json:"versions"`
}

// BasicFlowVersion represents basic information about a flow version.
type BasicFlowVersion struct {
	Version   int    `json:"version"`
	CreatedAt string `json:"createdAt"`
	IsActive  bool   `json:"isActive"`
}

// Link represents a hypermedia link for pagination.
type Link struct {
	Href string `json:"href"`
	Rel  string `json:"rel"`
}

// CallTarget describes one flow reachable from a starting flow via CALL nodes.
type CallTarget struct {
	FlowID   string
	FlowType providers.FlowType
}
