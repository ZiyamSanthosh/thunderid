// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package entity is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package entity

import (
	"context"
	"encoding/json/jsontext"
	"time"

	"github.com/thunder-id/thunderid/pkg/thunderid/services/governance"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages entities, the common base of users, agents and applications.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	AuthenticateEntity(
		ctx context.Context,
		identifiers map[string]interface{},
		credentials map[string]interface{},
	) (*AuthenticateResult, string, error)
	AuthenticateEntityByID(
		ctx context.Context,
		entityID string,
		credentials map[string]interface{},
	) (*AuthenticateResult, string, error)
	ClearAccessState(ctx context.Context, entityID string, methods []providers.AuthenticationMethod) error
	ClearAccessStateIfUnchanged(
		ctx context.Context,
		entityID string,
		method providers.AuthenticationMethod,
		revision int64,
	) (bool, error)
	ClearCascadeSuspension(ctx context.Context, entityID string) (bool, error)
	ClearOwnerSuspension(ctx context.Context, entityID string) (bool, error)
	ClearSuspension(
		ctx context.Context,
		entityID string,
		hold *governance.AccountHold,
		suspendedAt string,
	) (bool, error)
	CreateEntity(
		ctx context.Context,
		entity *providers.Entity,
		systemCredentials jsontext.Value,
		link *providers.LinkedAccount,
	) (*providers.Entity, error)
	DeleteEntity(ctx context.Context, entityID string) error
	EntityOUs(ctx context.Context, entityID string) ([]string, bool, error)
	FormLock(
		ctx context.Context,
		entityID string,
		method providers.AuthenticationMethod,
		observed governance.LockEntry,
		episode governance.LockEpisode,
		now time.Time,
	) (bool, error)
	GetCredentialsByType(ctx context.Context, entityID string, credType string) ([]StoredCredential, error)
	GetDeclaredCredentialValues(
		ctx context.Context,
		category providers.EntityCategory,
		entityType string,
		attributes jsontext.Value,
	) (map[string]string, error)
	GetEntitiesByIDs(ctx context.Context, entityIDs []string) ([]providers.Entity, error)
	GetEntity(ctx context.Context, entityID string) (*providers.Entity, error)
	GetEntityGroups(ctx context.Context, entityID string, limit int, offset int) ([]providers.EntityGroup, error)
	GetEntityList(
		ctx context.Context,
		category providers.EntityCategory,
		limit int,
		offset int,
		filters map[string]interface{},
	) ([]providers.Entity, error)
	GetEntityListByOUIDs(
		ctx context.Context,
		category providers.EntityCategory,
		ouIDs []string,
		limit int,
		offset int,
		filters map[string]interface{},
	) ([]providers.Entity, error)
	GetEntityListByProject(
		ctx context.Context,
		category providers.EntityCategory,
		projectID string,
		ouIDs []string,
		limit int,
		offset int,
	) ([]providers.Entity, error)
	GetEntityListBySystemAttributes(
		ctx context.Context,
		category providers.EntityCategory,
		sysQuery SystemAttributeQuery,
		limit int,
		offset int,
	) ([]providers.Entity, error)
	GetEntityListBySystemAttributesAndOUIDs(
		ctx context.Context,
		category providers.EntityCategory,
		sysQuery SystemAttributeQuery,
		ouIDs []string,
		limit int,
		offset int,
	) ([]providers.Entity, error)
	GetEntityListByType(
		ctx context.Context,
		category providers.EntityCategory,
		entityType string,
		limit int,
	) ([]providers.Entity, error)
	GetEntityListCount(
		ctx context.Context,
		category providers.EntityCategory,
		filters map[string]interface{},
	) (int, error)
	GetEntityListCountByOUIDs(
		ctx context.Context,
		category providers.EntityCategory,
		ouIDs []string,
		filters map[string]interface{},
	) (int, error)
	GetEntityListCountByProject(
		ctx context.Context,
		category providers.EntityCategory,
		projectID string,
		ouIDs []string,
	) (int, error)
	GetEntityListCountBySystemAttributes(
		ctx context.Context,
		category providers.EntityCategory,
		sysQuery SystemAttributeQuery,
	) (int, error)
	GetEntityListCountBySystemAttributesAndOUIDs(
		ctx context.Context,
		category providers.EntityCategory,
		sysQuery SystemAttributeQuery,
		ouIDs []string,
	) (int, error)
	GetEntityPageInOU(
		ctx context.Context,
		category providers.EntityCategory,
		ouID string,
		scope OUEntityScope,
		limit int,
		offset int,
		filters map[string]interface{},
	) (*OUEntityPage, error)
	GetEntityProfile(ctx context.Context, entityID string) (*providers.Entity, error)
	GetGovernedEntity(ctx context.Context, entityID string, seedMissing bool) (*governance.GovernedEntity, error)
	GetGroupCountForEntity(ctx context.Context, entityID string) (int, error)
	GetHeldCredentialTypes(ctx context.Context, entityID string) ([]string, error)
	GetLinkedEntities(ctx context.Context, idpID string, sub string) ([]providers.Entity, error)
	GetSharedResourceType(category providers.EntityCategory) (sharing.ResourceType, bool)
	GetTransitiveEntityGroups(ctx context.Context, entityID string) ([]providers.EntityGroup, error)
	GetTransitiveGroupAncestors(ctx context.Context, groupID string) ([]string, error)
	IdentifyEntity(ctx context.Context, filters map[string]interface{}) (*string, error)
	IncrementFailure(
		ctx context.Context,
		entityID string,
		method providers.AuthenticationMethod,
		now time.Time,
		windowStart time.Time,
	) (governance.LockEntry, bool, error)
	IsEntityDeclarative(ctx context.Context, entityID string) (bool, error)
	LinkAccount(ctx context.Context, entityID string, idpID string, sub string) error
	RecordAttributeVerification(ctx context.Context, record AttributeVerificationRecord) (bool, error)
	RecordLogin(ctx context.Context, entityID string, at time.Time, notBefore time.Time) error
	RegenerateClientSecret(
		ctx context.Context,
		category providers.EntityCategory,
		entityID string,
	) (*ClientSecretRegeneration, *common.ServiceError)
	RemoveCredential(ctx context.Context, entityID string, credentialType string) (string, error)
	ResolveLinkedAccounts(ctx context.Context, idpID string, sub string) ([]string, error)
	RotateClientSecret(
		ctx context.Context,
		entityID string,
		write func() *common.ServiceError,
	) (*common.ServiceError, *common.ServiceError)
	SearchEntities(ctx context.Context, filters map[string]interface{}) ([]providers.Entity, error)
	SetCascadeSuspension(ctx context.Context, entityID string, at time.Time) (bool, error)
	SetOwnerSuspension(ctx context.Context, entityID string, at time.Time) (bool, error)
	SetSuspension(ctx context.Context, entityID string, at time.Time, operatorNote string) (bool, error)
	SetValidUntil(ctx context.Context, entityID string, validUntil string) error
	UpdateAttributes(ctx context.Context, entityID string, attributes jsontext.Value) error
	UpdateCredentials(ctx context.Context, entityID string, plaintextUpdates jsontext.Value) error
	UpdateEntity(ctx context.Context, entityID string, entity *providers.Entity) (*providers.Entity, error)
	UpdateOwnership(ctx context.Context, entityID string, ouID string, projectID string) error
	UpdateSystemAttributes(ctx context.Context, entityID string, attrs jsontext.Value) error
	UpdateSystemCredentials(ctx context.Context, entityID string, plaintextUpdates jsontext.Value) error
	ValidateAttributes(ctx context.Context, entityID string, attributes jsontext.Value) error
	ValidateCredentials(ctx context.Context, entityID string, plaintextUpdates jsontext.Value) error
	ValidateEntityIDs(ctx context.Context, entityIDs []string) ([]string, error)
	ValidateEntityIDsInOUs(ctx context.Context, entityIDs []string, ouIDs []string) ([]string, error)
}
