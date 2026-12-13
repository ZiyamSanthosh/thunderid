// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

//nolint:lll
package agent

import (
	"encoding/json"

	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/inboundclient"
	tidsharing "github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// UpdateAgentRequest is the HTTP request body for updating an agent.
type UpdateAgentRequest struct {
	OUID        string                `json:"ouId,omitempty"`
	OUHandle    string                `json:"ouHandle,omitempty"`
	ProjectID   string                `json:"projectId,omitempty"`
	Type        string                `json:"type,omitempty"`
	Description string                `json:"description,omitempty"`
	LogoURL     string                `json:"logoUrl,omitempty"`
	Owner       *providers.AgentOwner `json:"owner,omitempty"`
	Delegated   bool                  `json:"delegated,omitempty"`
	Attributes  json.RawMessage       `json:"attributes,omitempty"`
	// ValidUntil is kept raw so an absent value, which leaves the lifespan unchanged, is told apart
	// from null, which removes the expiry.
	ValidUntil json.RawMessage `json:"validUntil,omitempty"`

	inboundclient.InboundAuthProfileReq
	InboundAuthConfig []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty"`
}

// AgentCompleteResponse is returned on create and update operations. Includes clientSecret
// in the embedded OAuth config when an OAuth profile was just provisioned.
type AgentCompleteResponse struct {
	ID          string                `json:"id,omitempty"`
	OUID        string                `json:"ouId,omitempty"`
	OUHandle    string                `json:"ouHandle,omitempty"`
	ProjectID   string                `json:"projectId,omitempty"`
	Type        string                `json:"type,omitempty"`
	Description string                `json:"description,omitempty"`
	LogoURL     string                `json:"logoUrl,omitempty"`
	Owner       *providers.AgentOwner `json:"owner,omitempty"`
	Attributes  json.RawMessage       `json:"attributes,omitempty"`
	// Status is the effective access status and what produced it, set on update responses.
	Status *providers.AccessStatusReport `json:"status,omitempty"`
	// LastLoginAt is when this agent was last granted access, set on update responses.
	LastLoginAt string    `json:"lastLoginAt,omitempty"`
	ValidUntil  string    `json:"validUntil,omitempty"`
	Lifespan    *Lifespan `json:"lifespan,omitempty"`

	Kind providers.AgentKind `json:"kind,omitempty"`

	inboundclient.InboundAuthProfileReq
	InboundAuthConfig []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty"`
}

// AgentGetResponse is returned on read operations. Excludes secrets (no clientSecret).
type AgentGetResponse struct {
	ID          string                `json:"id,omitempty"          yaml:"id,omitempty"`
	OUID        string                `json:"ouId,omitempty"        yaml:"ouId,omitempty"`
	OUHandle    string                `json:"ouHandle,omitempty"    yaml:"-"`
	ProjectID   string                `json:"projectId,omitempty"   yaml:"projectId,omitempty"`
	Type        string                `json:"type,omitempty"        yaml:"type,omitempty"`
	Display     string                `json:"display,omitempty"     yaml:"-"`
	Description string                `json:"description,omitempty" yaml:"description,omitempty"`
	LogoURL     string                `json:"logoUrl,omitempty"     yaml:"logoUrl,omitempty"`
	ClientID    string                `json:"clientId,omitempty"    yaml:"-"`
	Owner       *providers.AgentOwner `json:"owner,omitempty"       yaml:"owner,omitempty"`
	// Attributes holds the raw JSON for API responses; json.RawMessage cannot be
	// directly YAML-marshaled, so AttributesYAML carries the decoded map for export.
	Attributes     json.RawMessage        `json:"attributes,omitempty" yaml:"-"`
	AttributesYAML map[string]interface{} `json:"-"                    yaml:"attributes,omitempty"`
	// Credentials holds the agent's credentials by credential: a placeholder for each in an export, and
	// each value in what a write hands the value capturer. A read never returns it.
	Credentials map[string]interface{} `json:"-" yaml:"credentials,omitempty"`
	// SharingPolicies holds the sharing policies an export writes with the agent. A read never returns
	// them.
	SharingPolicies []tidsharing.PolicyRequest `json:"-" yaml:"sharingPolicies,omitempty"`
	// Status is the effective access status and what produced it, derived at read time: SUSPENDED
	// beats LOCKED beats ACTIVE. Read-only, and excluded from the YAML export as runtime state.
	Status *providers.AccessStatusReport `json:"status,omitempty" yaml:"-"`
	// LastLoginAt is when this agent was last granted access. Recorded by the runtime, never by a
	// profile write, and absent until a sign-in has been recorded.
	LastLoginAt string    `json:"lastLoginAt,omitempty" yaml:"-"`
	ValidUntil  string    `json:"validUntil,omitempty" yaml:"validUntil,omitempty"`
	Lifespan    *Lifespan `json:"lifespan,omitempty"   yaml:"-"`
	IsReadOnly  bool      `json:"isReadOnly"           yaml:"-"`
	// IsOwnedByOU says whether the organization unit the agent is read in owns it rather than being shared it.
	IsOwnedByOU *bool `json:"isOwnedByOU,omitempty" yaml:"-"`

	Kind providers.AgentKind `json:"kind,omitempty" yaml:"kind,omitempty"`

	inboundclient.InboundAuthProfileReq `yaml:",inline"`
	InboundAuthConfig                   []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty" yaml:"inboundAuthConfig,omitempty"`
}

// BasicAgentResponse is the summary view used in list responses.
type BasicAgentResponse struct {
	ID          string                `json:"id,omitempty"`
	OUID        string                `json:"ouId,omitempty"`
	OUHandle    string                `json:"ouHandle,omitempty"`
	ProjectID   string                `json:"projectId,omitempty"`
	Type        string                `json:"type,omitempty"`
	Display     string                `json:"display,omitempty"`
	Description string                `json:"description,omitempty"`
	LogoURL     string                `json:"logoUrl,omitempty"`
	ClientID    string                `json:"clientId,omitempty"`
	Owner       *providers.AgentOwner `json:"owner,omitempty"`
	Attributes  json.RawMessage       `json:"attributes,omitempty"`
	ValidUntil  string                `json:"validUntil,omitempty"`
	Lifespan    *Lifespan             `json:"lifespan,omitempty"`
	IsReadOnly  bool                  `json:"isReadOnly"`
	// Status is the effective access status and what produced it, derived at read time.
	Status *providers.AccessStatusReport `json:"status,omitempty"`
	// LastLoginAt is when this agent was last granted access. Absent until a sign-in has been
	// recorded.
	LastLoginAt string `json:"lastLoginAt,omitempty"`
	// IsOwnedByOU says whether the listed organization unit owns the agent rather than being shared it.
	IsOwnedByOU *bool `json:"isOwnedByOU,omitempty"`

	Kind providers.AgentKind `json:"kind,omitempty"`
}

// Lifespan reports where an agent stands in its lifespan, derived on every read.
type Lifespan struct {
	Phase LifespanPhase `json:"phase"`
}

// LifespanPhase is the phase of an agent's lifespan.
type LifespanPhase string

const (
	// LifespanPhaseUnbounded is a lifespan that never ends.
	LifespanPhaseUnbounded LifespanPhase = "UNBOUNDED"
	// LifespanPhaseActive is a lifespan whose end is still ahead.
	LifespanPhaseActive LifespanPhase = "ACTIVE"
	// LifespanPhaseExpired is a lifespan whose end has passed.
	LifespanPhaseExpired LifespanPhase = "EXPIRED"
)

// ClientSecretResponse carries a newly generated client secret. It is returned once, when the secret is
// generated, and no read returns it again.
type ClientSecretResponse struct {
	ClientSecret string `json:"clientSecret"`
	// RevocationIncomplete is set when the secret is stored but revoking the tokens issued while it was
	// being written failed. Regenerating again revokes them.
	RevocationIncomplete bool `json:"revocationIncomplete,omitempty"`
	// Revoked reports that the tokens the old secret issued were revoked. It is false where tokens are
	// not revoked, as on a control plane, which issues none.
	Revoked bool `json:"-"`
}

// UpdateOwnedAgentRequest is the body of an owner's update of their agent: the whole part the owner may change.
// Attributes, grant types and redirect URIs are required; a description left out is cleared.
type UpdateOwnedAgentRequest struct {
	Description  string                `json:"description,omitempty"`
	Attributes   json.RawMessage       `json:"attributes,omitempty"`
	GrantTypes   []providers.GrantType `json:"grantTypes,omitempty"`
	RedirectURIs []string              `json:"redirectUris,omitempty"`
}

// AgentListResponse is the paginated list response.
type AgentListResponse struct {
	TotalResults int                  `json:"totalResults"`
	StartIndex   int                  `json:"startIndex"`
	Count        int                  `json:"count"`
	Agents       []BasicAgentResponse `json:"agents"`
	Links        []tidservices.Link   `json:"links"`
}

// AgentGroup is the group representation used in agent group list responses.
type AgentGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	OUID string `json:"ouId"`
}

// AgentGroupListResponse is the paginated response for an agent's group memberships.
type AgentGroupListResponse struct {
	TotalResults int                `json:"totalResults"`
	StartIndex   int                `json:"startIndex"`
	Count        int                `json:"count"`
	Groups       []AgentGroup       `json:"groups"`
	Links        []tidservices.Link `json:"links"`
}

// AgentRoleListResponse is the paginated response for an agent's assigned roles (direct and
// group-inherited). Roles are represented by name only, matching what the underlying role
// lookup returns.
type AgentRoleListResponse struct {
	TotalResults int                `json:"totalResults"`
	StartIndex   int                `json:"startIndex"`
	Count        int                `json:"count"`
	Roles        []string           `json:"roles"`
	Links        []tidservices.Link `json:"links"`
}
