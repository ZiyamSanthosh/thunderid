// Copyright 2025 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package role

import (
	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	tidrole "github.com/thunder-id/thunderid/pkg/thunderid/services/role"
)

// AssignmentResponse represents an assignment of a role to a user or group.
type AssignmentResponse struct {
	ID         string               `json:"id"`
	Type       tidrole.AssigneeType `json:"type"`
	OUID       string               `json:"ouId"`
	Display    string               `json:"display,omitempty"`
	IsReadOnly bool                 `json:"isReadOnly"`
}

// AssignmentRequest represents an assignment of a role to a user or group.
type AssignmentRequest struct {
	ID   string               `json:"id"   native:"required"`
	Type tidrole.AssigneeType `json:"type" native:"required,oneof=user app agent group"`
}

// RoleSummaryResponse represents the basic information of a role.
type RoleSummaryResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	OUID        string `json:"ouId"`
	OUHandle    string `json:"ouHandle,omitempty"`
	ProjectID   string `json:"projectId,omitempty"`
	IsReadOnly  bool   `json:"isReadOnly"`
	IsOwnedByOU bool   `json:"isOwnedByOU"`
}

// RoleResponse represents a complete role with permissions.
type RoleResponse struct {
	ID          string                        `json:"id"`
	Name        string                        `json:"name"`
	Description string                        `json:"description,omitempty"`
	OUID        string                        `json:"ouId"`
	OUHandle    string                        `json:"ouHandle,omitempty"`
	ProjectID   string                        `json:"projectId,omitempty"`
	IsOwnedByOU bool                          `json:"isOwnedByOU"`
	IsReadOnly  bool                          `json:"isReadOnly"`
	Permissions []tidrole.ResourcePermissions `json:"permissions"`
}

// CreateRoleRequest represents the request body for creating a role.
type CreateRoleRequest struct {
	Name        string                        `json:"name"                  native:"required,min=1,max=100"`
	Description string                        `json:"description,omitempty"`
	OUID        string                        `json:"ouId,omitempty"`
	ProjectID   string                        `json:"projectId,omitempty"`
	Permissions []tidrole.ResourcePermissions `json:"permissions"`
	Assignments []AssignmentRequest           `json:"assignments,omitempty"`
}

// CreateRoleResponse represents the response body for creating a role.
type CreateRoleResponse struct {
	ID          string                        `json:"id"`
	Name        string                        `json:"name"`
	Description string                        `json:"description,omitempty"`
	OUID        string                        `json:"ouId"`
	OUHandle    string                        `json:"ouHandle,omitempty"`
	ProjectID   string                        `json:"projectId,omitempty"`
	Permissions []tidrole.ResourcePermissions `json:"permissions"`
	Assignments []AssignmentResponse          `json:"assignments,omitempty"`
}

// UpdateRoleRequest represents the request body for updating a role.
type UpdateRoleRequest struct {
	Name        string                        `json:"name"                  native:"required,min=1,max=100"`
	Description string                        `json:"description,omitempty"`
	OUID        string                        `json:"ouId,omitempty"`
	ProjectID   string                        `json:"projectId,omitempty"`
	Permissions []tidrole.ResourcePermissions `json:"permissions"`
}

// AssignmentsRequest represents the request body for adding or removing assignments.
// OUID names the organization unit the assignments are made in; empty means the role's owner.
type AssignmentsRequest struct {
	OUID        string              `json:"ouId,omitempty"`
	Assignments []AssignmentRequest `json:"assignments" native:"required,min=1,dive"`
}

// RoleListResponse represents the response for listing roles with pagination.
type RoleListResponse struct {
	TotalResults int                   `json:"totalResults"`
	StartIndex   int                   `json:"startIndex"`
	Count        int                   `json:"count"`
	Roles        []RoleSummaryResponse `json:"roles"`
	Links        []tidservices.Link    `json:"links"`
}

// AssignmentListResponse represents the response for listing role assignments with pagination.
type AssignmentListResponse struct {
	TotalResults int                  `json:"totalResults"`
	StartIndex   int                  `json:"startIndex"`
	Count        int                  `json:"count"`
	Assignments  []AssignmentResponse `json:"assignments"`
	Links        []tidservices.Link   `json:"links"`
}

// Internal service layer structs - used for business logic processing

// MandatedAssignment is a role assignment written by a sharing policy.
type MandatedAssignment struct {
	RoleID     string
	Assignment tidrole.RoleAssignment
}

// MandatedFilter narrows a policy's mandated assignments; an empty OUID matches every unit.
type MandatedFilter struct {
	OUID   string
	RoleID string
}

// MandatedRoleUnit is one role a sharing policy mandates in one organization unit.
type MandatedRoleUnit struct {
	PolicyID string
	RoleID   string
	OUID     string
}
