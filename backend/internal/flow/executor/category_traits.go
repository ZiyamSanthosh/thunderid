// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"github.com/thunder-id/thunderid/internal/flow/common"
	"github.com/thunder-id/thunderid/internal/user"
	tidentitytype "github.com/thunder-id/thunderid/pkg/thunderid/services/entitytype"
	tidgroup "github.com/thunder-id/thunderid/pkg/thunderid/services/group"
	tidrole "github.com/thunder-id/thunderid/pkg/thunderid/services/role"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// categoryTraits is what the executors need to know about an entity category.
type categoryTraits struct {
	// groupMemberType represents an entity of the category in a group.
	groupMemberType tidgroup.MemberType
	// roleAssigneeType represents an entity of the category in a role assignment.
	roleAssigneeType tidrole.AssigneeType
	// attributeConflictCode is what the category's management service raises when a unique
	// attribute already belongs to another entity.
	attributeConflictCode string
	// applicationAllowedTypes returns the entity types the application admits for the category.
	applicationAllowedTypes func(ctx *providers.NodeContext) []string
	// allowedTypesProperty names the node property that narrows the category's types.
	allowedTypesProperty string
	// recordFields are carried on the entity's own record rather than in its schema.
	recordFields []string
	// missingRecordFields reports which record fields the flow still has to collect.
	missingRecordFields func(ctx *providers.NodeContext) []providers.Input
}

// categoryTraitsByCategory holds the traits of every supported category. Supporting a new one
// means adding an entry.
var categoryTraitsByCategory = map[tidentitytype.TypeCategory]categoryTraits{
	tidentitytype.TypeCategoryUser: {
		groupMemberType:       tidgroup.MemberTypeUser,
		roleAssigneeType:      tidrole.AssigneeTypeUser,
		attributeConflictCode: user.ErrorAttributeConflict.Code,
		applicationAllowedTypes: func(ctx *providers.NodeContext) []string {
			return ctx.Application.AllowedUserTypes
		},
		allowedTypesProperty: propertyKeyAllowedUserTypes,
	},
	tidentitytype.TypeCategoryAgent: {
		groupMemberType:       tidgroup.MemberTypeAgent,
		roleAssigneeType:      tidrole.AssigneeTypeAgent,
		attributeConflictCode: agentAttributeConflictCode,
		applicationAllowedTypes: func(ctx *providers.NodeContext) []string {
			return ctx.Application.AllowedAgentTypes
		},
		allowedTypesProperty: common.NodePropertyAllowedAgentTypes,
		recordFields: []string{
			ownerIDKey, delegatedKey, redirectURIsKey, authFlowIDKey, allowedUserTypesKey, publicKeyKey, jwksURIKey,
			authFlowHandleKey, alwaysPromptConsentKey, kindKey,
		},
		missingRecordFields: missingAgentRecordFields,
	},
}

// traitsFor returns the traits of the category, falling back to the user category so an
// unrecognized one behaves as it did before any other was supported.
func traitsFor(category tidentitytype.TypeCategory) categoryTraits {
	if traits, ok := categoryTraitsByCategory[category]; ok {
		return traits
	}

	return categoryTraitsByCategory[tidentitytype.TypeCategoryUser]
}

// missingAgentRecordFields returns the record fields an agent still has to collect.
func missingAgentRecordFields(ctx *providers.NodeContext) []providers.Input {
	missing := make([]providers.Input, 0, 3)

	// Delegation is what makes a callback, a login flow and a user type necessary. A value that
	// cannot be read is reported when the entity is created, so it is treated as absent here.
	if delegated, _ := agentDelegation(ctx); delegated {
		for _, field := range []struct{ key, inputType string }{
			{redirectURIsKey, providers.InputTypeText},
			{authFlowIDKey, providers.InputTypeAuthFlowSelect},
			{allowedUserTypesKey, providers.InputTypeUserTypeSelect},
		} {
			if !hasCollectedOnBehalfOfValue(ctx, field.key) {
				missing = append(missing, requiredInput(field.key, field.inputType))
			}
		}
	}

	return missing
}

// hasCollectedOnBehalfOfValue reports whether the flow collected a usable value for an on-behalf-of
// input. A list of separators alone, such as " , ", carries no redirect URI, so it counts as absent.
func hasCollectedOnBehalfOfValue(ctx *providers.NodeContext, key string) bool {
	value := collectedValue(ctx, key)
	if key == redirectURIsKey {
		return len(splitTrimmed(value)) > 0
	}

	return value != ""
}

// requiredTextInput describes a text field the flow must collect.
func requiredTextInput(identifier string) providers.Input {
	return requiredInput(identifier, providers.InputTypeText)
}

// requiredInput describes a field of the given input type that the flow must collect.
func requiredInput(identifier, inputType string) providers.Input {
	return providers.Input{
		Identifier: identifier,
		Type:       inputType,
		Required:   true,
	}
}

// hasRecordValues reports whether the flow collected any of the category's record fields.
func hasRecordValues(ctx *providers.NodeContext, category tidentitytype.TypeCategory) bool {
	for _, key := range traitsFor(category).recordFields {
		if collectedValue(ctx, key) != "" {
			return true
		}
	}

	return false
}

// missingNonSchemaAttributes returns the record fields the category still has to collect.
func missingNonSchemaAttributes(ctx *providers.NodeContext,
	category tidentitytype.TypeCategory) []providers.Input {
	missing := traitsFor(category).missingRecordFields
	if missing == nil {
		return nil
	}

	return missing(ctx)
}
