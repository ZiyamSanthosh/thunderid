// Copyright 2025-2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package model defines the data structures for the application module.
//
//nolint:lll
package model

import (
	inboundmodel "github.com/thunder-id/thunderid/internal/inboundclient/model"
	tidapplication "github.com/thunder-id/thunderid/pkg/thunderid/services/application"
	tidinboundclient "github.com/thunder-id/thunderid/pkg/thunderid/services/inboundclient"
	tidsharing "github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// BasicApplicationDTO represents a simplified data transfer object for application service operations.
type BasicApplicationDTO struct {
	ID                        string
	Name                      string
	Description               string
	AuthFlowID                string
	RegistrationFlowID        string
	IsRegistrationFlowEnabled bool
	RecoveryFlowID            string
	IsRecoveryFlowEnabled     bool
	SignOutFlowID             string
	ThemeID                   string
	LayoutID                  string
	Type                      tidapplication.ApplicationType
	Template                  string
	ClientID                  string
	LogoURL                   string
	IsReadOnly                bool
}

// ApplicationProcessedDTO represents the processed data transfer object for application service operations.
type ApplicationProcessedDTO struct {
	ID          string                         `yaml:"id,omitempty"`
	OUID        string                         `yaml:"ouId,omitempty"`
	ProjectID   string                         `yaml:"-"`
	Name        string                         `yaml:"name,omitempty"`
	Description string                         `yaml:"description,omitempty"`
	Type        tidapplication.ApplicationType `yaml:"type,omitempty"`
	Template    string                         `yaml:"template,omitempty"`
	// Status is the effective access status, derived from the entity at read time. Read-only.
	Status *providers.ApplicationStatusReport `yaml:"-"`

	URL       string `yaml:"url,omitempty"`
	LogoURL   string `yaml:"logoUrl,omitempty"`
	TosURI    string `yaml:"tosUri,omitempty"`
	PolicyURI string `yaml:"policyUri,omitempty"`
	Contacts  []string

	providers.InboundAuthProfile `yaml:",inline"`
	InboundAuthConfig            []inboundmodel.InboundAuthConfigProcessed `yaml:"inboundAuthConfig,omitempty"`
	Metadata                     map[string]interface{}                    `yaml:"metadata,omitempty"`
}

// ApplicationRequest represents the request structure for creating or updating an application.
type ApplicationRequest struct {
	OUID        string                         `json:"ouId,omitempty" yaml:"ouId,omitempty"`
	ProjectID   string                         `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Name        string                         `json:"name" yaml:"name" native:"required,min=1,max=100"`
	Description string                         `json:"description" yaml:"description"`
	Type        tidapplication.ApplicationType `json:"type,omitempty" yaml:"type,omitempty"`
	Template    string                         `json:"template,omitempty" yaml:"template,omitempty"`
	FlowSecret  string                         `json:"flowSecret,omitempty" yaml:"flowSecret,omitempty"`
	URL         string                         `json:"url,omitempty" yaml:"url,omitempty" native:"omitempty,url,max=2048"`
	LogoURL     string                         `json:"logoUrl,omitempty" yaml:"logoUrl,omitempty" native:"omitempty,url,max=2048"`
	TosURI      string                         `json:"tosUri,omitempty" yaml:"tosUri,omitempty" native:"omitempty,url,max=2048"`
	PolicyURI   string                         `json:"policyUri,omitempty" yaml:"policyUri,omitempty" native:"omitempty,url,max=2048"`
	Contacts    []string                       `json:"contacts,omitempty" yaml:"contacts,omitempty"`

	tidinboundclient.InboundAuthProfileReq `yaml:",inline"`

	InboundAuthConfig []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty" yaml:"inboundAuthConfig,omitempty"`
	Metadata          map[string]interface{}                  `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// ApplicationRequestWithID represents the request structure for importing an application using file based runtime.
type ApplicationRequestWithID struct {
	ID          string                         `json:"id" yaml:"id"`
	OUID        string                         `json:"ouId,omitempty" yaml:"ouId,omitempty"`
	OUHandle    string                         `json:"ouHandle,omitempty" yaml:"ouHandle,omitempty"`
	ProjectID   string                         `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Name        string                         `json:"name" yaml:"name"`
	Description string                         `json:"description" yaml:"description"`
	Type        tidapplication.ApplicationType `json:"type,omitempty" yaml:"type,omitempty"`
	Template    string                         `json:"template,omitempty" yaml:"template,omitempty"`
	FlowSecret  string                         `json:"flowSecret,omitempty" yaml:"flowSecret,omitempty"`
	URL         string                         `json:"url,omitempty" yaml:"url,omitempty"`
	LogoURL     string                         `json:"logoUrl,omitempty" yaml:"logoUrl,omitempty"`
	TosURI      string                         `json:"tosUri,omitempty" yaml:"tosUri,omitempty"`
	PolicyURI   string                         `json:"policyUri,omitempty" yaml:"policyUri,omitempty"`
	Contacts    []string                       `json:"contacts,omitempty" yaml:"contacts,omitempty"`

	tidinboundclient.InboundAuthProfileReq `yaml:",inline"`

	InboundAuthConfig []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty" yaml:"inboundAuthConfig,omitempty"`
	Metadata          map[string]interface{}                  `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	SharingPolicies   []tidsharing.PolicyRequest              `json:"sharingPolicies,omitempty" yaml:"sharingPolicies,omitempty"`
}

// ApplicationCompleteResponse represents the complete response structure for an application.
type ApplicationCompleteResponse struct {
	ID          string                         `json:"id,omitempty"`
	OUID        string                         `json:"ouId,omitempty"`
	ProjectID   string                         `json:"projectId,omitempty"`
	Name        string                         `json:"name"`
	Description string                         `json:"description,omitempty"`
	ClientID    string                         `json:"clientId,omitempty"`
	Type        tidapplication.ApplicationType `json:"type,omitempty"`
	Template    string                         `json:"template,omitempty"`
	FlowSecret  string                         `json:"flowSecret,omitempty"`
	URL         string                         `json:"url,omitempty"`
	LogoURL     string                         `json:"logoUrl,omitempty"`
	TosURI      string                         `json:"tosUri,omitempty"`
	PolicyURI   string                         `json:"policyUri,omitempty"`
	Contacts    []string                       `json:"contacts,omitempty"`
	// Status is the effective access status, set on update responses.
	Status *providers.ApplicationStatusReport `json:"status,omitempty"`

	tidinboundclient.InboundAuthProfileReq

	InboundAuthConfig []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty"`
	Metadata          map[string]interface{}                  `json:"metadata,omitempty"`
}

// ApplicationGetResponse represents the response structure for getting an application.
type ApplicationGetResponse struct {
	ID          string                         `json:"id,omitempty"`
	OUID        string                         `json:"ouId,omitempty"`
	ProjectID   string                         `json:"projectId,omitempty"`
	Name        string                         `json:"name"`
	Description string                         `json:"description,omitempty"`
	ClientID    string                         `json:"clientId,omitempty"`
	Type        tidapplication.ApplicationType `json:"type,omitempty"`
	Template    string                         `json:"template,omitempty"`
	URL         string                         `json:"url,omitempty"`
	LogoURL     string                         `json:"logoUrl,omitempty"`
	TosURI      string                         `json:"tosUri,omitempty"`
	PolicyURI   string                         `json:"policyUri,omitempty"`
	Contacts    []string                       `json:"contacts,omitempty"`
	// Status is the effective access status, derived at read time.
	Status *providers.ApplicationStatusReport `json:"status,omitempty"`

	tidinboundclient.InboundAuthProfileReq

	InboundAuthConfig []inboundmodel.InboundAuthConfig `json:"inboundAuthConfig,omitempty"`
	Metadata          map[string]interface{}           `json:"metadata,omitempty"`
	// IsOwnedByOU says whether the organization unit the application is read in owns it rather than being
	// shared it.
	IsOwnedByOU *bool `json:"isOwnedByOU,omitempty"`
	// IsReadOnly reports that the organization unit the application is read in cannot change it.
	IsReadOnly bool `json:"isReadOnly,omitempty"`
}
