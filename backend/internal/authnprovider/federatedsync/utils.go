// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package federatedsync

import (
	"encoding/json"
	"reflect"

	tidgroup "github.com/thunder-id/thunderid/pkg/thunderid/services/group"
	tidrole "github.com/thunder-id/thunderid/pkg/thunderid/services/role"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"

	systemutils "github.com/thunder-id/thunderid/internal/system/utils"
)

// resolvedMappedAttributes returns the local attributes whose connection mapping finds its external
// attribute in claims.
func resolvedMappedAttributes(claims map[string]interface{},
	mappings []providers.AttributeMapping) map[string]bool {
	mapped := make(map[string]bool, len(mappings))
	for _, mapping := range mappings {
		if _, ok := systemutils.GetNestedValue(claims, mapping.ExternalAttribute); ok {
			mapped[mapping.LocalAttribute] = true
		}
	}
	return mapped
}

// jsonEqual reports whether a and b hold the same value once encoded, so a stored number and a received
// one of a different Go type compare equal. Values that can't be encoded are never equal.
func jsonEqual(a, b interface{}) bool {
	normalize := func(v interface{}) (interface{}, bool) {
		encoded, err := json.Marshal(v)
		if err != nil {
			return nil, false
		}
		var out interface{}
		if err := json.Unmarshal(encoded, &out); err != nil {
			return nil, false
		}
		return out, true
	}
	normalizedA, okA := normalize(a)
	normalizedB, okB := normalize(b)
	return okA && okB && reflect.DeepEqual(normalizedA, normalizedB)
}

// groupMemberType returns how an entity of the category is named as a group member.
func groupMemberType(category providers.EntityCategory) tidgroup.MemberType {
	switch category {
	case providers.EntityCategoryApp:
		return tidgroup.MemberTypeApp
	case providers.EntityCategoryAgent:
		return tidgroup.MemberTypeAgent
	default:
		return tidgroup.MemberTypeUser
	}
}

// roleAssigneeType returns how an entity of the category is named as a role assignee.
func roleAssigneeType(category providers.EntityCategory) tidrole.AssigneeType {
	switch category {
	case providers.EntityCategoryApp:
		return tidrole.AssigneeTypeApp
	case providers.EntityCategoryAgent:
		return tidrole.AssigneeTypeAgent
	default:
		return tidrole.AssigneeTypeUser
	}
}
