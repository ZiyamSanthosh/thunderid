// Copyright 2025 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package ou

import (
	"context"

	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	tidou "github.com/thunder-id/thunderid/pkg/thunderid/services/ou"
)

// OrganizationUnitRequest represents the request body for creating an organization unit.
type OrganizationUnitRequest struct {
	Handle                    string  `json:"handle" native:"required,min=1,max=100"`
	Name                      string  `json:"name" native:"required,min=1,max=100"`
	Description               string  `json:"description,omitempty"`
	Parent                    *string `json:"parent" native:"omitempty,max=255"`
	ProjectID                 string  `json:"projectId,omitempty"`
	ThemeID                   string  `json:"themeId,omitempty"`
	LayoutID                  string  `json:"layoutId,omitempty"`
	AuthFlowID                string  `json:"authFlowId,omitempty"`
	RegistrationFlowID        string  `json:"registrationFlowId,omitempty"`
	IsRegistrationFlowEnabled bool    `json:"isRegistrationFlowEnabled"`
	RecoveryFlowID            string  `json:"recoveryFlowId,omitempty"`
	IsRecoveryFlowEnabled     bool    `json:"isRecoveryFlowEnabled"`
	SignOutFlowID             string  `json:"signOutFlowId,omitempty"`
	UserOnboardingFlowID      string  `json:"userOnboardingFlowId,omitempty"`
	LogoURL                   string  `json:"logoUrl,omitempty" native:"omitempty,url,max=2048"`
	TosURI                    string  `json:"tosUri,omitempty" native:"omitempty,url,max=2048"`
	PolicyURI                 string  `json:"policyUri,omitempty" native:"omitempty,url,max=2048"`
	CookiePolicyURI           string  `json:"cookiePolicyUri,omitempty" native:"omitempty,url,max=2048"`
}

// OUUserResolver provides access to user data for an organization unit
// without requiring direct import of the user package.
type OUUserResolver interface {
	// GetUserListByOUID returns one page of the users an organization unit owns, followed by the ones
	// shared into it, and the total across every page.
	GetUserListByOUID(
		ctx context.Context, ouID string, limit, offset int, includeDisplay bool) ([]tidou.User, int, error)
	GetResourceDependencies(
		ctx context.Context, resourceType, id string) ([]tidservices.ResourceDependency, error)
}

// OUGroupResolver provides access to group data for an organization unit
// without requiring direct import of the group package.
type OUGroupResolver interface {
	GetGroupCountByOUID(ctx context.Context, ouID string) (int, error)
	GetGroupListByOUID(ctx context.Context, ouID string, limit, offset int) ([]tidou.Group, error)
	GetResourceDependencies(
		ctx context.Context, resourceType, id string) ([]tidservices.ResourceDependency, error)
}

// OURoleResolver provides access to role data for an organization unit
// without requiring direct import of the role package.
type OURoleResolver interface {
	// GetRoleListByOUID returns one page of the roles an organization unit owns, followed by the ones
	// shared with it, and the total across every page.
	GetRoleListByOUID(ctx context.Context, ouID string, limit, offset int) ([]tidou.Role, int, error)
}
