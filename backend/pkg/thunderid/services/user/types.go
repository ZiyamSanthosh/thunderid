// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package user

import (
	"encoding/json"

	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// UserListResponse represents the response for listing users with pagination.
type UserListResponse struct {
	TotalResults int                `json:"totalResults"`
	StartIndex   int                `json:"startIndex"`
	Count        int                `json:"count"`
	Users        []providers.User   `json:"users"`
	Links        []tidservices.Link `json:"links"`
}

// AccessibleOrganizationUnit is one organization unit the signed-in user can access.
type AccessibleOrganizationUnit struct {
	ID      string `json:"id"`
	Handle  string `json:"handle"`
	Name    string `json:"name"`
	LogoURL string `json:"logoUrl,omitempty"`
}

// UserOrganizationUnitListResponse is one page of the organization units a user can access.
type UserOrganizationUnitListResponse struct {
	TotalResults      int                          `json:"totalResults"`
	StartIndex        int                          `json:"startIndex"`
	Count             int                          `json:"count"`
	OrganizationUnits []AccessibleOrganizationUnit `json:"organizationUnits"`
	Links             []tidservices.Link           `json:"links"`
}

// AccessibleOrganizationUnitListResponse is one page of the organization units the signed-in user
// can access.
type AccessibleOrganizationUnitListResponse struct {
	// Current is the organization unit the list is relative to: the one the caller's token was
	// issued for, or the user's own.
	Current string `json:"current"`
	UserOrganizationUnitListResponse
}

// UserGroupListResponse represents the response for listing groups that a user belongs to.
type UserGroupListResponse struct {
	TotalResults int                     `json:"totalResults"`
	StartIndex   int                     `json:"startIndex"`
	Count        int                     `json:"count"`
	Groups       []providers.EntityGroup `json:"groups"`
	Links        []tidservices.Link      `json:"links"`
}

// UpdateSelfUserCredentialRequest is the body of a change to one of the signed-in user's own credentials.
type UpdateSelfUserCredentialRequest struct {
	// Name is the credential attribute, such as password.
	Name string `json:"name"`
	// CurrentValue is the credential's current value, required when the user holds the credential.
	CurrentValue string `json:"currentValue,omitempty"`
	// NewValue is the value to set.
	NewValue string `json:"newValue"`
}

// CreateUserByPathRequest represents the request body for creating a user under a handle path.
type CreateUserByPathRequest struct {
	Type       string          `json:"type"                 native:"required"`
	Groups     []string        `json:"groups,omitempty"`
	Attributes json.RawMessage `json:"attributes,omitempty"`
}
