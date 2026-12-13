// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package services

// ExportError represents errors that occurred during export.
type ExportError struct {
	ResourceType string `json:"resourceType"`
	ResourceID   string `json:"resourceId,omitempty"`
	Error        string `json:"error"`
	Code         string `json:"code,omitempty"`
}

// CredAlgorithm represents the supported credential hashing algorithms.
type CredAlgorithm string

const (
	// SHA256 represents the SHA-256 hashing algorithm.
	SHA256 CredAlgorithm = "SHA256"
	// PBKDF2 represents the PBKDF2 key derivation function.
	PBKDF2 CredAlgorithm = "PBKDF2"
	// ARGON2ID represents the Argon2id key derivation function.
	ARGON2ID CredAlgorithm = "ARGON2ID"
)

// CredParameters holds the parameters for credential hashing algorithms.
type CredParameters struct {
	Iterations  int
	Parallelism int
	Memory      int
	KeySize     int
	Salt        string
}

// PermissionSet maps a resource server ID to the permissions granted on that resource server.
type PermissionSet map[string][]string

// ResourceDependency describes one resource that references another resource.
type ResourceDependency struct {
	ResourceType     string `json:"resourceType"`
	ID               string `json:"id"`
	DisplayName      string `json:"displayName"`
	BehaviorOnDelete string `json:"behaviorOnDelete"`
}

// DependenciesResponse is the aggregated, serialisable result of a dependency lookup.
// TotalResults and Summary are nil when dependency data is unavailable (i.e. a
// provider failed to report); callers must treat nil as "unknown" and an empty
// result as "confirmed empty".
type DependenciesResponse struct {
	TotalResults *int                 `json:"totalResults"`
	Count        int                  `json:"count"`
	Summary      map[string]int       `json:"summary"`
	Usages       []ResourceDependency `json:"usages"`
}

// Authentication is the wire form of an outbound authentication configuration: a discriminator
// plus a property bag whose keys come from the registered method. It is the one shape every
// resource that dials out with credentials carries, on the REST API, in a declarative document
// and in export output alike, so the three always read the same. Keeping the bag generic is
// what lets a new method be added without a schema change.
//
// Type is a plain string rather than a Type so an unrecognized value survives decoding and is
// rejected by Validate with a descriptive message. On a response the secret values are masked.
type Authentication struct {
	Type       string            `yaml:"type"                 json:"type"`
	Properties map[string]string `yaml:"properties,omitempty" json:"properties,omitempty"`
}
