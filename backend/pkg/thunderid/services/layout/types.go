// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"encoding/json"
)

// Layout represents a layout configuration.
type Layout struct {
	ID          string          `json:"id" yaml:"id,omitempty"`
	Handle      string          `json:"handle" yaml:"handle"`
	DisplayName string          `json:"displayName" yaml:"displayName"`
	Description string          `json:"description,omitempty" yaml:"description,omitempty"`
	ProjectID   string          `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Layout      json.RawMessage `json:"layout" yaml:"layout"`
	CreatedAt   string          `json:"createdAt" yaml:"createdAt,omitempty"`
	UpdatedAt   string          `json:"updatedAt" yaml:"updatedAt,omitempty"`
	IsReadOnly  bool            `json:"isReadOnly" yaml:"isReadOnly"`
}

// CreateLayoutRequestWithID represents the service-level request for creating a layout, including an optional ID.
type CreateLayoutRequestWithID struct {
	ID          string          `json:"id,omitempty" yaml:"id,omitempty"`
	Handle      string          `json:"handle"`
	DisplayName string          `json:"displayName"`
	Description string          `json:"description,omitempty"`
	ProjectID   string          `json:"projectId,omitempty"`
	Layout      json.RawMessage `json:"layout"`
}

// UpdateLayoutRequest represents the request body for updating a layout configuration.
type UpdateLayoutRequest struct {
	Handle      string          `json:"handle"`
	DisplayName string          `json:"displayName"`
	Description string          `json:"description,omitempty"`
	ProjectID   string          `json:"projectId,omitempty"`
	Layout      json.RawMessage `json:"layout"`
}

// Link represents a pagination link.
type Link struct {
	Href string
	Rel  string
}

// LayoutList represents the result of listing layout configurations.
type LayoutList struct {
	TotalResults int
	StartIndex   int
	Count        int
	Layouts      []Layout
	Links        []Link
}
