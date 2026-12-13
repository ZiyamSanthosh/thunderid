// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package variable

import "github.com/thunder-id/thunderid/pkg/thunderid/services"

// Variable is a named value whose contents are readable.
type Variable struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// VariableRequest creates a variable.
type VariableRequest struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

// VariableUpdateRequest replaces a variable's value.
type VariableUpdateRequest struct {
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

// VariableListResponse is a page of variables.
type VariableListResponse struct {
	TotalResults int             `json:"totalResults"`
	StartIndex   int             `json:"startIndex"`
	Count        int             `json:"count"`
	Variables    []Variable      `json:"variables"`
	Links        []services.Link `json:"links"`
}

// ListQuery selects a page of a listing. Limit must be between 1 and 100 and Offset must not be negative.
// Names, NamePrefix and NameEquals narrow the result; NamePrefix and NameEquals cannot both be set.
type ListQuery struct {
	Limit  int
	Offset int
	// Names, when set, restricts the result to these. A name with nothing stored is absent from the
	// result rather than an error: the caller is asking which of these exist.
	Names []string
	// NamePrefix keeps the names that start with it.
	NamePrefix string
	// NameEquals keeps the name equal to it.
	NameEquals string
}
