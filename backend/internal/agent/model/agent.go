// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package model defines the data transfer objects for the agent module.
//
//nolint:lll
package model

import (
	"encoding/json"

	tidinboundclient "github.com/thunder-id/thunderid/pkg/thunderid/services/inboundclient"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// AgentSystemAttributes holds the agent fields kept in the entity SystemAttributes blob.
type AgentSystemAttributes struct {
	Description string
	Owner       *providers.AgentOwner
	ClientID    string
	Kind        providers.AgentKind
}

// AgentRequestWithID is the YAML-aware struct used for declarative resource loading.
// Attributes uses map[string]interface{} (not json.RawMessage) so the YAML library can
// deserialize nested maps; the entity parser converts it to json.RawMessage before storage.
type AgentRequestWithID struct {
	ID          string                 `json:"id"                    yaml:"id"`
	OUID        string                 `json:"ouId,omitempty"        yaml:"ouId,omitempty"`
	OUHandle    string                 `json:"ouHandle,omitempty"    yaml:"ouHandle,omitempty"`
	ProjectID   string                 `json:"projectId,omitempty"   yaml:"projectId,omitempty"`
	Type        string                 `json:"type"                  yaml:"type"`
	Description string                 `json:"description,omitempty" yaml:"description,omitempty"`
	LogoURL     string                 `json:"logoUrl,omitempty"     yaml:"logoUrl,omitempty"`
	Owner       *providers.AgentOwner  `json:"owner,omitempty"       yaml:"owner,omitempty"`
	Attributes  map[string]interface{} `json:"attributes,omitempty"  yaml:"attributes,omitempty"`
	ValidUntil  string                 `json:"validUntil,omitempty"  yaml:"validUntil,omitempty"`
	Kind        providers.AgentKind    `json:"kind,omitempty"        yaml:"kind,omitempty"`
	// Credentials holds the value of each of the agent's credentials, by credential.
	Credentials map[string]interface{} `json:"-"                     yaml:"credentials,omitempty"`

	tidinboundclient.InboundAuthProfileReq `yaml:",inline"`
	InboundAuthConfig                      []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty" yaml:"inboundAuthConfig,omitempty"`
}

// CreateAgentRequest is the HTTP request body for creating an agent.
type CreateAgentRequest struct {
	OUID        string                `json:"ouId,omitempty"`
	OUHandle    string                `json:"ouHandle,omitempty"`
	ProjectID   string                `json:"projectId,omitempty"`
	Type        string                `json:"type" native:"required"`
	Description string                `json:"description,omitempty"`
	LogoURL     string                `json:"logoUrl,omitempty"`
	Owner       *providers.AgentOwner `json:"owner,omitempty"`
	Delegated   bool                  `json:"delegated,omitempty"`
	Attributes  json.RawMessage       `json:"attributes,omitempty"`
	ValidUntil  *string               `json:"validUntil,omitempty"`

	Kind providers.AgentKind `json:"kind,omitempty"`

	tidinboundclient.InboundAuthProfileReq
	InboundAuthConfig []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty"`
}

// UpdateAgentCredentialsRequest is the body of an administrator's credential update.
type UpdateAgentCredentialsRequest struct {
	Credentials json.RawMessage `json:"credentials,omitempty"`
}

// UpdateOwnedAgentCredentialsRequest is the body of an owner's credential update.
type UpdateOwnedAgentCredentialsRequest struct {
	Attributes json.RawMessage `json:"attributes,omitempty"`
}

// SuspendOwnedAgentsResponse reports how many of the owner's agents a suspend-all suspended.
type SuspendOwnedAgentsResponse struct {
	SuspendedCount int `json:"suspendedCount"`
}
