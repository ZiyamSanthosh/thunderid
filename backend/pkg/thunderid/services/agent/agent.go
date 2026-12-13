// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package agent is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package agent

import (
	"context"
	"encoding/json/jsontext"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages AI agents.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateAgent(ctx context.Context, agent *providers.Agent) (*AgentCompleteResponse, *common.ServiceError)
	DeleteAgent(ctx context.Context, agentID string) *common.ServiceError
	DeleteOwnedAgent(ctx context.Context, ownerID string, agentID string, kind providers.AgentKind) *common.ServiceError
	GetAgent(ctx context.Context, agentID string, includeDisplay bool) (*AgentGetResponse, *common.ServiceError)
	GetAgentByClientID(
		ctx context.Context,
		clientID string,
		includeDisplay bool,
	) (*AgentGetResponse, *common.ServiceError)
	GetAgentGroups(
		ctx context.Context,
		agentID string,
		limit int,
		offset int,
	) (*AgentGroupListResponse, *common.ServiceError)
	GetAgentList(
		ctx context.Context,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*AgentListResponse, *common.ServiceError)
	GetAgentListByOwner(
		ctx context.Context,
		ownerID string,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*AgentListResponse, *common.ServiceError)
	GetAgentListByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
		filters map[string]interface{},
		includeDisplay bool,
	) (*AgentListResponse, *common.ServiceError)
	GetAgentRoles(
		ctx context.Context,
		agentID string,
		limit int,
		offset int,
	) (*AgentRoleListResponse, *common.ServiceError)
	GetClientRules(ctx context.Context, agentID string) (*providers.ClientRules, *common.ServiceError)
	GetOwnedAgent(
		ctx context.Context,
		ownerID string,
		agentID string,
		includeDisplay bool,
	) (*AgentGetResponse, *common.ServiceError)
	GetOwnedAgents(
		ctx context.Context,
		ownerID string,
		kind providers.AgentKind,
		limit int,
		offset int,
	) (*AgentListResponse, *common.ServiceError)
	RegenerateAgentSecret(ctx context.Context, agentID string) (*ClientSecretResponse, *common.ServiceError)
	SuspendOwnedAgent(
		ctx context.Context,
		ownerID string,
		agentID string,
		kind providers.AgentKind,
	) *common.ServiceError
	SuspendOwnedAgents(ctx context.Context, ownerID string, kind providers.AgentKind) (int, *common.ServiceError)
	UnsuspendOwnedAgent(
		ctx context.Context,
		ownerID string,
		agentID string,
		kind providers.AgentKind,
	) *common.ServiceError
	UpdateAgent(
		ctx context.Context,
		agentID string,
		req *UpdateAgentRequest,
	) (*AgentCompleteResponse, *common.ServiceError)
	UpdateAgentCredentials(ctx context.Context, agentID string, credentials jsontext.Value) *common.ServiceError
	UpdateOwnedAgent(
		ctx context.Context,
		ownerID string,
		agentID string,
		kind providers.AgentKind,
		req *UpdateOwnedAgentRequest,
	) (*AgentCompleteResponse, *common.ServiceError)
	UpdateOwnedAgentCredentials(
		ctx context.Context,
		ownerID string,
		agentID string,
		kind providers.AgentKind,
		credentials jsontext.Value,
	) *common.ServiceError
	ValidateAgent(
		ctx context.Context,
		agent *providers.Agent,
		excludeID string,
	) (string, string, providers.InboundClient, *common.ServiceError)
	ValidateClientSecretRegeneration(ctx context.Context, agentID string) *common.ServiceError
}
