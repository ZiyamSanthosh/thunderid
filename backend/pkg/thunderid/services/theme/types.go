// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"encoding/json"
)

// Theme represents a theme configuration.
type Theme struct {
	ID          string          `json:"id" yaml:"id,omitempty"`
	Handle      string          `json:"handle" yaml:"handle"`
	DisplayName string          `json:"displayName" yaml:"displayName"`
	Description string          `json:"description" yaml:"description,omitempty"`
	ProjectID   string          `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Theme       json.RawMessage `json:"theme" yaml:"theme"`
	CreatedAt   string          `json:"createdAt" yaml:"createdAt,omitempty"`
	UpdatedAt   string          `json:"updatedAt" yaml:"updatedAt,omitempty"`
	IsReadOnly  bool            `json:"isReadOnly" yaml:"isReadOnly"`
}

// CreateThemeRequestWithID represents the service-level request for creating a theme, including an optional ID.
type CreateThemeRequestWithID struct {
	ID          string          `json:"id,omitempty" yaml:"id,omitempty"`
	Handle      string          `json:"handle"`
	DisplayName string          `json:"displayName"`
	Description string          `json:"description"`
	ProjectID   string          `json:"projectId,omitempty"`
	Theme       json.RawMessage `json:"theme"`
}

// UpdateThemeRequest represents the request body for updating a theme configuration.
type UpdateThemeRequest struct {
	Handle      string          `json:"handle"`
	DisplayName string          `json:"displayName"`
	Description string          `json:"description"`
	ProjectID   string          `json:"projectId,omitempty"`
	Theme       json.RawMessage `json:"theme"`
}

// Link represents a pagination link.
type Link struct {
	Href string
	Rel  string
}

// ThemeList represents the result of listing theme configurations.
type ThemeList struct {
	TotalResults int
	StartIndex   int
	Count        int
	Themes       []Theme
	Links        []Link
}
