// Copyright 2025-2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package entitytype

import (
	"encoding/json"

	tidentitytype "github.com/thunder-id/thunderid/pkg/thunderid/services/entitytype"
)

// DefaultAgentTypeHandle is the handle of the agent type that setup creates in the default organization unit.
const DefaultAgentTypeHandle = "default"

// Note: Complex JSON schema type definitions (array, boolean, number, object, schema, string)
// are kept in the model/ subdirectory to maintain clean separation and better organization.
// This file contains only the simple DTOs and API request/response structures.

// CreateEntityTypeRequest represents the request body for creating an entity type.
type CreateEntityTypeRequest struct {
	Handle                string                          `json:"handle" native:"required,min=1,max=100"`
	DisplayName           string                          `json:"displayName" native:"required,min=1"`
	OUID                  string                          `json:"ouId" native:"required"`
	AllowSelfRegistration bool                            `json:"allowSelfRegistration,omitempty"`
	SystemAttributes      *tidentitytype.SystemAttributes `json:"systemAttributes,omitempty"`
	Schema                json.RawMessage                 `json:"schema" native:"required"`
}

// EntityTypeRequestWithID represents the request structure for creating an entity type from
// file-based config.
type EntityTypeRequestWithID struct {
	ID                    string                          `yaml:"id"`
	Category              tidentitytype.TypeCategory      `yaml:"category,omitempty"`
	Handle                string                          `yaml:"handle"`
	DisplayName           string                          `yaml:"displayName"`
	OUID                  string                          `yaml:"ouId,omitempty"`
	OUHandle              string                          `yaml:"ouHandle,omitempty"`
	AllowSelfRegistration bool                            `yaml:"allowSelfRegistration,omitempty"`
	SystemAttributes      *tidentitytype.SystemAttributes `yaml:"systemAttributes,omitempty"`
	Schema                interface{}                     `yaml:"schema"`
}
