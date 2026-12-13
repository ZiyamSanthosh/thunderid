// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package presentation

// TrustedAuthority is a trusted issuer certificate registered on a presentation
// definition. Certificate holds the PEM-encoded X.509 certificate that roots the
// issuer's x5c chain.
type TrustedAuthority struct {
	Name        string `json:"name" yaml:"name"`
	Certificate string `json:"certificate,omitempty" yaml:"certificate,omitempty"`
}

// PresentationDefinitionDTO is the managed representation of an OpenID4VP
// presentation definition. The verifier identity is engine-level configuration
// shared by every definition, so it is not part of the definition.
type PresentationDefinitionDTO struct {
	ID              string   `json:"id" yaml:"id"`
	Handle          string   `json:"handle" yaml:"handle"`
	OUID            string   `json:"ouId" yaml:"ouId,omitempty"`
	OUHandle        string   `json:"ouHandle,omitempty" yaml:"ouHandle,omitempty"`
	ProjectID       string   `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Name            string   `json:"name,omitempty" yaml:"name,omitempty"`
	Description     string   `json:"description,omitempty" yaml:"description,omitempty"`
	VCT             string   `json:"vct" yaml:"vct"`
	Format          string   `json:"format,omitempty" yaml:"format,omitempty"`
	RequestedClaims []string `json:"requestedClaims,omitempty" yaml:"requestedClaims,omitempty"`
	MandatoryClaims []string `json:"mandatoryClaims,omitempty" yaml:"mandatoryClaims,omitempty"`
	OptionalClaims  []string `json:"optionalClaims,omitempty" yaml:"optionalClaims,omitempty"`
	// ClaimValues constrains specific claims (by dotted path) to an allowed set
	// of values, emitted as DCQL "values" and enforced at verification.
	ClaimValues map[string][]string `json:"claimValues,omitempty" yaml:"claimValues,omitempty"`
	// EnforceTrustedIssuer is set only on an export, and always to true. Every presentation is verified against
	// TrustedAuthorities, but a gateway from before that was mandatory reads a missing value as not enforced.
	// TODO: Remove this field, and where the exporter sets it, once no gateway that predates mandatory issuer
	// trust reads exports.
	EnforceTrustedIssuer bool `json:"-" yaml:"enforceTrustedIssuer,omitempty"`
	// TrustedAuthorities holds the trusted issuer certificates of this definition. Every presentation is
	// verified against them, so a definition has at least one.
	TrustedAuthorities []TrustedAuthority `json:"trustedAuthorities,omitempty" yaml:"trustedAuthorities,omitempty"`
	// SubjectClaim names the mandatory claim (dotted path) that identifies the holder at sign-in, such as a
	// national identifier. Empty means the definition only verifies presentations and cannot sign users in.
	SubjectClaim string `json:"subjectClaim,omitempty" yaml:"subjectClaim,omitempty"`
}

// PresentationDefinitionList is the minimal projection returned by the list
// endpoint. It contains only the fields the management UI renders in the table.
type PresentationDefinitionList struct {
	ID        string `json:"id"`
	Handle    string `json:"handle"`
	OUID      string `json:"ouId"`
	OUHandle  string `json:"ouHandle,omitempty"`
	ProjectID string `json:"projectId,omitempty"`
	Name      string `json:"name,omitempty"`
	VCT       string `json:"vct"`
	Format    string `json:"format"`
}
