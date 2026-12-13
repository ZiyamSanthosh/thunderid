// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package entitytype

import (
	"encoding/json"
)

// AttributeInfo holds an attribute name, its required and credential status, and its human-readable
// display label. DisplayName may be empty when the schema definition omits the `displayName` field;
// callers should fall back to Attribute when rendering a label.
type AttributeInfo struct {
	Attribute   string
	DisplayName string
	Type        string
	Required    bool
	Credential  bool
	Unique      bool
	// Enum holds the permitted values in schema order when the property constrains them, and is
	// empty otherwise.
	Enum []string
	// DisplayOrder is the attribute's position among the others when it is collected, lower first
	// and attribute name for the same order, and nil when the schema does not set one.
	DisplayOrder *int
	// HiddenOnCreate is true when an optional attribute is not asked for when an account is created.
	HiddenOnCreate bool
}

// AttributeFilter selects top-level schema properties by their characteristics. Credential and
// non-credential properties are included independently via AllowCredential / AllowNonCredential.
// RequiredOnly and UniqueOnly further restrict the result to required / unique properties, and Type
// (when non-empty) restricts to properties of that type (e.g. "string").
type AttributeFilter struct {
	AllowCredential    bool
	AllowNonCredential bool
	RequiredOnly       bool
	UniqueOnly         bool
	Type               string
}

// TypeCategory identifies the kind of entity that an entity type describes.
type TypeCategory string

const (
	// TypeCategoryUser categorizes schemas used to native user entities.
	TypeCategoryUser TypeCategory = "user"
	// TypeCategoryAgent categorizes schemas used to native agent entities.
	TypeCategoryAgent TypeCategory = "agent"
)

// IsValid reports whether the category is one of the known fixed values.
func (c TypeCategory) IsValid() bool {
	return c == TypeCategoryUser || c == TypeCategoryAgent
}

// SystemAttributes holds system-level metadata for an entity type.
// Stored as a JSON column for extensibility — new fields can be added without DB migrations.
type SystemAttributes struct {
	Display       string `json:"display,omitempty" yaml:"display,omitempty"`
	PrimaryEmail  string `json:"primaryEmail,omitempty" yaml:"primaryEmail,omitempty"`
	PrimaryMobile string `json:"primaryMobile,omitempty" yaml:"primaryMobile,omitempty"`
}

// EntityType represents an entity-type schema definition.
type EntityType struct {
	ID                    string            `json:"id,omitempty" yaml:"id,omitempty"`
	Category              TypeCategory      `json:"-" yaml:"category,omitempty"`
	Handle                string            `json:"handle,omitempty" yaml:"handle"`
	DisplayName           string            `json:"displayName,omitempty" yaml:"displayName"`
	OUID                  string            `json:"ouId" yaml:"ouId"`
	OUHandle              string            `json:"ouHandle,omitempty" yaml:"-"`
	AllowSelfRegistration bool              `json:"allowSelfRegistration" yaml:"allowSelfRegistration,omitempty"`
	SystemAttributes      *SystemAttributes `json:"systemAttributes,omitempty" yaml:"systemAttributes,omitempty"`
	Schema                json.RawMessage   `json:"schema,omitempty" yaml:"schema"`
	// IsReadOnly marks a type a control plane deployed. It is never exported.
	IsReadOnly bool `json:"isReadOnly" yaml:"-"`
}

// EntityTypeListItem represents a simplified entity type for listing operations.
// Category is internal — see EntityType for the rationale.
type EntityTypeListItem struct {
	ID                    string            `json:"id,omitempty"`
	Category              TypeCategory      `json:"-"`
	Handle                string            `json:"handle,omitempty"`
	DisplayName           string            `json:"displayName,omitempty"`
	OUID                  string            `json:"ouId"`
	OUHandle              string            `json:"ouHandle,omitempty"`
	AllowSelfRegistration bool              `json:"allowSelfRegistration"`
	SystemAttributes      *SystemAttributes `json:"systemAttributes,omitempty"`
	IsReadOnly            bool              `json:"isReadOnly"`
}

// Link represents a hypermedia link in the API response.
type Link struct {
	Href string `json:"href,omitempty"`
	Rel  string `json:"rel,omitempty"`
}

// EntityTypeListResponse represents the response for listing entity types with pagination.
type EntityTypeListResponse struct {
	TotalResults int                  `json:"totalResults"`
	StartIndex   int                  `json:"startIndex"`
	Count        int                  `json:"count"`
	Types        []EntityTypeListItem `json:"types"`
	Links        []Link               `json:"links"`
}

// CreateEntityTypeRequestWithID represents the service-level request for creating an entity type,
// including an optional ID.
type CreateEntityTypeRequestWithID struct {
	ID                    string            `json:"id,omitempty" yaml:"id,omitempty"`
	Handle                string            `json:"handle" native:"required,min=1,max=100"`
	DisplayName           string            `json:"displayName" native:"required,min=1"`
	OUID                  string            `json:"ouId" native:"required"`
	OUHandle              string            `json:"ouHandle,omitempty"`
	AllowSelfRegistration bool              `json:"allowSelfRegistration,omitempty"`
	SystemAttributes      *SystemAttributes `json:"systemAttributes,omitempty"`
	Schema                json.RawMessage   `json:"schema" native:"required"`
}

// UpdateEntityTypeRequest represents the request body for updating an entity type.
type UpdateEntityTypeRequest struct {
	Handle                string            `json:"handle,omitempty"`
	DisplayName           string            `json:"displayName" native:"required,min=1"`
	OUID                  string            `json:"ouId" native:"required"`
	OUHandle              string            `json:"ouHandle,omitempty"`
	AllowSelfRegistration bool              `json:"allowSelfRegistration,omitempty"`
	SystemAttributes      *SystemAttributes `json:"systemAttributes,omitempty"`
	Schema                json.RawMessage   `json:"schema"`
}
