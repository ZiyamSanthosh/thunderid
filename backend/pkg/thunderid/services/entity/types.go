// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package entity

import (
	"time"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// ClientSecretRegeneration is a client secret just generated and stored. It is the only time the secret
// can be read, since it is hashed on write.
type ClientSecretRegeneration struct {
	ClientSecret string
	// Revoked reports that the system flows ran around the write and revoked what the old secret issued,
	// up to the write. It is false where system flows are off, as on a control plane, and when the
	// revocation after the write failed.
	Revoked bool
	// RevocationError is set when the secret is stored but revoking the tokens issued while it was written
	// failed. Regenerating again revokes them.
	RevocationError *common.ServiceError
}

// SystemAttributeQuery selects the entities of a category whose system attributes hold the given
// values.
type SystemAttributeQuery struct {
	// SystemAttributes are matched against the system attributes only. At least one is required.
	SystemAttributes map[string]interface{}
	// Attributes are matched the way the list filters match them.
	Attributes map[string]interface{}
}

// OUEntityScope selects which of an organization unit's entities a page lists.
type OUEntityScope int

const (
	// OUEntityScopeAll lists the entities the organization unit owns, followed by the ones shared into it.
	// It is the zero value, so a page lists both unless told otherwise.
	OUEntityScopeAll OUEntityScope = iota
	// OUEntityScopeOwned lists only the entities the organization unit owns.
	OUEntityScopeOwned
	// OUEntityScopeShared lists only the entities shared into the organization unit.
	OUEntityScopeShared
)

// OUEntityPage is one page of the entities an organization unit owns, followed by the ones shared
// into it.
type OUEntityPage struct {
	// Owned holds the page's entities the organization unit owns.
	Owned []providers.Entity
	// Shared holds the page's entities shared into the organization unit.
	Shared []providers.Entity
	// TotalResults counts the owned and shared entities across every page.
	TotalResults int
}

// AuthenticateResult represents the result of an entity authentication.
type AuthenticateResult struct {
	EntityID       string                   `json:"entityId"`
	EntityCategory providers.EntityCategory `json:"entityCategory"`
	EntityType     string                   `json:"entityType"`
	OUID           string                   `json:"ouId"`
}

// StoredCredential represents a single credential entry stored in the entity's schema or
// system credentials column.
type StoredCredential struct {
	StorageAlgo       services.CredAlgorithm  `json:"storageAlgo"`
	StorageAlgoParams services.CredParameters `json:"storageAlgoParams"`
	Value             string                  `json:"value"`
}

// AttributeVerificationRecord is a verification to record: the attribute of an entity of the given category and type,
// the canonical value it was proved for, and when.
type AttributeVerificationRecord struct {
	EntityID       string
	EntityCategory providers.EntityCategory
	EntityType     string
	Attribute      string
	Value          string
	VerifiedAt     time.Time
}
