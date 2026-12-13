// Copyright 2025-2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package user

import (
	"encoding/json"

	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Credential represents the credentials of a user.
type Credential struct {
	StorageType       string                     `json:"storageType"`
	StorageAlgo       tidservices.CredAlgorithm  `json:"storageAlgo"`
	StorageAlgoParams tidservices.CredParameters `json:"storageAlgoParams"`
	Value             string                     `json:"value"`
}

// Credentials represents the credential storage structure where credentials are organized by type.
// Key: Credential type (e.g., "password", "pin", "secret", "passkey")
// Value: Array of credentials of that type
type Credentials map[CredentialType][]Credential

// accessibleOUScopeSiblings narrows the organization units a user can access to the current one and
// those sharing its parent.
const accessibleOUScopeSiblings = "siblings"

// UserGroup represents a group with basic information for user endpoints.
type UserGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	OUID string `json:"ouId"`
}

// CreateUserRequest represents the request body for creating a user.
type CreateUserRequest struct {
	OUID       string          `json:"ouId,omitempty"`
	ProjectID  string          `json:"projectId,omitempty"`
	Type       string          `json:"type"                 native:"required"`
	Groups     []string        `json:"groups,omitempty"`
	Attributes json.RawMessage `json:"attributes,omitempty" native:"omitempty"`
}

// UpdateUserRequest represents the request body for updating a user.
type UpdateUserRequest struct {
	OUID       string          `json:"ouId,omitempty"`
	Type       string          `json:"type,omitempty"`
	Groups     []string        `json:"groups,omitempty"`
	Attributes json.RawMessage `json:"attributes,omitempty"`
}

// UpdateSelfUserRequest represents the request body for updating the authenticated user.
type UpdateSelfUserRequest struct {
	Attributes json.RawMessage `json:"attributes,omitempty"`
}

// UpdateUserCredentialsRequest represents the request body for updating user credentials by an admin.
type UpdateUserCredentialsRequest struct {
	Credentials json.RawMessage `json:"credentials,omitempty"`
}

// entityToUser converts an Entity to a User, without its access status.
func entityToUser(e *providers.Entity) providers.User {
	return providers.User{
		ID:         e.ID,
		OUID:       e.OUID,
		ProjectID:  e.ProjectID,
		Type:       e.Type,
		Attributes: e.Attributes,
		IsReadOnly: e.IsReadOnly,
	}
}

// entitiesToUsers converts a slice of Entity to a slice of User.
func entitiesToUsers(entities []providers.Entity) []providers.User {
	users := make([]providers.User, len(entities))
	for i := range entities {
		users[i] = entityToUser(&entities[i])
	}
	return users
}

// userToEntity converts a User to an Entity for storage.
func userToEntity(u *providers.User) *providers.Entity {
	return &providers.Entity{
		ID:         u.ID,
		Category:   providers.EntityCategoryUser,
		Type:       u.Type,
		OUID:       u.OUID,
		ProjectID:  u.ProjectID,
		State:      providers.EntityStateActive,
		Attributes: u.Attributes,
	}
}

// credentialsToJSON marshals user Credentials to JSON for entity storage.
func credentialsToJSON(creds Credentials) (json.RawMessage, error) {
	if len(creds) == 0 {
		return nil, nil
	}
	data, err := json.Marshal(creds)
	if err != nil {
		return nil, err
	}
	return data, nil
}
