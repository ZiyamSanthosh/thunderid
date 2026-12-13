// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package entitytype is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package entitytype

import (
	"context"
	"encoding/json/jsontext"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages user and agent types and their schemas.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateEntityType(
		ctx context.Context,
		category TypeCategory,
		request CreateEntityTypeRequestWithID,
	) (*EntityType, *common.ServiceError)
	DeleteEntityType(ctx context.Context, category TypeCategory, schemaID string) *common.ServiceError
	GetAttributes(
		ctx context.Context,
		category TypeCategory,
		entityType string,
		filter AttributeFilter,
	) ([]AttributeInfo, *common.ServiceError)
	GetAttributesForEntityType(
		ctx context.Context,
		entityType string,
		filter AttributeFilter,
	) (map[TypeCategory][]AttributeInfo, *common.ServiceError)
	GetDisplayAttributesByHandles(
		ctx context.Context,
		category TypeCategory,
		handles []string,
	) (map[string]string, *common.ServiceError)
	GetEntityType(
		ctx context.Context,
		category TypeCategory,
		schemaID string,
		includeDisplay bool,
	) (*EntityType, *common.ServiceError)
	GetEntityTypeByHandle(ctx context.Context, category TypeCategory, handle string) (*EntityType, *common.ServiceError)
	GetEntityTypeList(
		ctx context.Context,
		category TypeCategory,
		limit int,
		offset int,
		includeDisplay bool,
	) (*EntityTypeListResponse, *common.ServiceError)
	GetEntityTypeSchema(ctx context.Context, category TypeCategory, handle string) (*EntityType, *common.ServiceError)
	GetUniqueAttributes(ctx context.Context, category TypeCategory, entityType string) ([]string, *common.ServiceError)
	ResolveEntityTypeHandles(ctx context.Context, entityType *EntityType) *common.ServiceError
	UpdateEntityType(
		ctx context.Context,
		category TypeCategory,
		schemaID string,
		request UpdateEntityTypeRequest,
	) (*EntityType, *common.ServiceError)
	ValidateEntity(
		ctx context.Context,
		category TypeCategory,
		entityType string,
		attributes jsontext.Value,
		skipCredentialRequired bool,
	) (bool, *common.ServiceError)
	ValidateEntityUniqueness(
		ctx context.Context,
		category TypeCategory,
		entityType string,
		attributes jsontext.Value,
		exists func(map[string]interface{}) (bool, error),
	) (bool, *common.ServiceError)
	ValidateEntityValues(
		ctx context.Context,
		category TypeCategory,
		entityType string,
		attributes jsontext.Value,
	) (bool, *common.ServiceError)
}
