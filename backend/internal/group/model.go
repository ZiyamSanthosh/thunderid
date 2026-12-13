// Copyright 2025 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package group

import (
	tidgroup "github.com/thunder-id/thunderid/pkg/thunderid/services/group"
)

// GroupBasicDAO represents a data access object for basic group information,
type GroupBasicDAO struct {
	ID          string
	Name        string
	Description string
	OUID        string
	ProjectID   string
	IsReadOnly  bool
}

// GroupDAO represents a data access object for a group, used for database operations.
type GroupDAO struct {
	ID          string
	Name        string
	Description string
	OUID        string
	ProjectID   string
	Members     []tidgroup.Member
	IsReadOnly  bool
}

// MembersRequest represents the request body for adding or removing members from a group.
type MembersRequest struct {
	Members []tidgroup.Member `json:"members"`
}

// memberRevocation is a removed member's flow inputs and what its pre flow shared for its post flow.
type memberRevocation struct {
	inputs map[string]string
	shared map[string]string
}
