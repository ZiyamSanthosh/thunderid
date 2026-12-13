// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package ou

import (
	"time"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// OwnerErrors are the errors a kind of resource answers with when it refuses the organization unit that owns it, so
// each kind keeps its own error codes.
type OwnerErrors struct {
	// Required is returned when neither an id nor a handle is given for a new resource.
	Required common.ServiceError
	// NotFound is returned when the organization unit named does not exist.
	NotFound common.ServiceError
	// Changed is returned when the organization unit named for an existing resource is not the one it has.
	Changed common.ServiceError
}

// OrganizationUnit is the management representation of an organization unit. It backs the REST
// API, the declarative YAML resource and the persistence layer. The runtime sees only the narrower
// OrganizationUnit.
type OrganizationUnit struct {
	ID                        string    `json:"id" yaml:"id"`
	Handle                    string    `json:"handle" yaml:"handle"`
	Name                      string    `json:"name" yaml:"name"`
	Description               string    `json:"description,omitempty" yaml:"description,omitempty"`
	Parent                    *string   `json:"parent" yaml:"parent"`
	ProjectID                 string    `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	ThemeID                   string    `json:"themeId,omitempty" yaml:"themeId,omitempty"`
	LayoutID                  string    `json:"layoutId,omitempty" yaml:"layoutId,omitempty"`
	AuthFlowID                string    `json:"authFlowId,omitempty" yaml:"authFlowId,omitempty"`
	RegistrationFlowID        string    `json:"registrationFlowId,omitempty" yaml:"registrationFlowId,omitempty"`
	IsRegistrationFlowEnabled bool      `json:"isRegistrationFlowEnabled" yaml:"isRegistrationFlowEnabled"`
	RecoveryFlowID            string    `json:"recoveryFlowId,omitempty" yaml:"recoveryFlowId,omitempty"`
	IsRecoveryFlowEnabled     bool      `json:"isRecoveryFlowEnabled" yaml:"isRecoveryFlowEnabled"`
	SignOutFlowID             string    `json:"signOutFlowId,omitempty" yaml:"signOutFlowId,omitempty"`
	UserOnboardingFlowID      string    `json:"userOnboardingFlowId,omitempty" yaml:"userOnboardingFlowId,omitempty"`
	LogoURL                   string    `json:"logoUrl,omitempty" yaml:"logoUrl,omitempty"`
	TosURI                    string    `json:"tosUri,omitempty" yaml:"tosUri,omitempty"`
	PolicyURI                 string    `json:"policyUri,omitempty" yaml:"policyUri,omitempty"`
	CookiePolicyURI           string    `json:"cookiePolicyUri,omitempty" yaml:"cookiePolicyUri,omitempty"`
	CreatedAt                 time.Time `json:"createdAt" yaml:"createdAt"`
	UpdatedAt                 time.Time `json:"updatedAt" yaml:"updatedAt"`
	// IsReadOnly marks an organization unit declared in a resource file or deployed by a control plane.
	// It is never exported.
	IsReadOnly bool `json:"isReadOnly" yaml:"-"`
}

// OrganizationUnitRequestWithID represents the request body for creating an organization unit
// in import/declarative paths where preserving IDs is required.
type OrganizationUnitRequestWithID struct {
	ID                        string  `json:"id" yaml:"id" native:"required"`
	Handle                    string  `json:"handle" yaml:"handle" native:"required,min=1,max=100"`
	Name                      string  `json:"name" yaml:"name" native:"required,min=1,max=100"`
	Description               string  `json:"description,omitempty" yaml:"description,omitempty"`
	Parent                    *string `json:"parent" yaml:"parent"`
	ProjectID                 string  `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	ThemeID                   string  `json:"themeId,omitempty" yaml:"themeId,omitempty"`
	LayoutID                  string  `json:"layoutId,omitempty" yaml:"layoutId,omitempty"`
	AuthFlowID                string  `json:"authFlowId,omitempty" yaml:"authFlowId,omitempty"`
	RegistrationFlowID        string  `json:"registrationFlowId,omitempty" yaml:"registrationFlowId,omitempty"`
	IsRegistrationFlowEnabled bool    `json:"isRegistrationFlowEnabled" yaml:"isRegistrationFlowEnabled"`
	RecoveryFlowID            string  `json:"recoveryFlowId,omitempty" yaml:"recoveryFlowId,omitempty"`
	IsRecoveryFlowEnabled     bool    `json:"isRecoveryFlowEnabled" yaml:"isRecoveryFlowEnabled"`
	SignOutFlowID             string  `json:"signOutFlowId,omitempty" yaml:"signOutFlowId,omitempty"`
	UserOnboardingFlowID      string  `json:"userOnboardingFlowId,omitempty" yaml:"userOnboardingFlowId,omitempty"`

	// Branding URIs, validated as absolute URLs on the management API.
	LogoURL         string `json:"logoUrl,omitempty" yaml:"logoUrl,omitempty" native:"omitempty,url,max=2048"`
	TosURI          string `json:"tosUri,omitempty" yaml:"tosUri,omitempty" native:"omitempty,url,max=2048"`
	PolicyURI       string `json:"policyUri,omitempty" yaml:"policyUri,omitempty" native:"omitempty,url,max=2048"`
	CookiePolicyURI string `json:"cookiePolicyUri,omitempty" yaml:"cookiePolicyUri,omitempty" native:"url,max=2048"`
}

// OrganizationUnitListResponse represents the response for listing organization units with pagination.
type OrganizationUnitListResponse struct {
	TotalResults      int                     `json:"totalResults"`
	StartIndex        int                     `json:"startIndex"`
	Count             int                     `json:"count"`
	OrganizationUnits []OrganizationUnitBasic `json:"organizationUnits"`
	Links             []services.Link         `json:"links"`
}

// OrganizationUnitBasic represents the basic information of an organization unit.
type OrganizationUnitBasic struct {
	ID          string `json:"id"`
	Handle      string `json:"handle"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	ProjectID   string `json:"projectId,omitempty"`
	// Parent is the ID of the parent organization unit, omitted for a root organization unit.
	Parent     *string `json:"parent,omitempty"`
	LogoURL    string  `json:"logoUrl,omitempty"`
	IsReadOnly bool    `json:"isReadOnly"`
	// IsSystem marks the system organization unit where a placement listing lists it.
	IsSystem  bool      `json:"isSystem,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// User represents a user with basic information for OU endpoints. IsOwnedByOU reports whether the
// organization unit owns the user rather than being shared it.
type User struct {
	ID          string `json:"id"`
	Type        string `json:"type,omitempty"`
	Display     string `json:"display,omitempty"`
	IsOwnedByOU bool   `json:"isOwnedByOU"`
}

// Group represents a group with basic information for OU endpoints.
type Group struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UserListResponse represents the response for listing users in an organization unit.
type UserListResponse struct {
	TotalResults int             `json:"totalResults"`
	StartIndex   int             `json:"startIndex"`
	Count        int             `json:"count"`
	Users        []User          `json:"users"`
	Links        []services.Link `json:"links"`
}

// GroupListResponse represents the response for listing groups in an organization unit.
type GroupListResponse struct {
	TotalResults int             `json:"totalResults"`
	StartIndex   int             `json:"startIndex"`
	Count        int             `json:"count"`
	Groups       []Group         `json:"groups"`
	Links        []services.Link `json:"links"`
}

// Role represents a role with basic information for OU endpoints. IsOwnedByOU reports whether the
// organization unit owns the role rather than being shared it.
type Role struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	IsReadOnly  bool   `json:"isReadOnly"`
	IsOwnedByOU bool   `json:"isOwnedByOU"`
}

// RoleListResponse represents the response for listing roles in an organization unit.
type RoleListResponse struct {
	TotalResults int             `json:"totalResults"`
	StartIndex   int             `json:"startIndex"`
	Count        int             `json:"count"`
	Roles        []Role          `json:"roles"`
	Links        []services.Link `json:"links"`
}
