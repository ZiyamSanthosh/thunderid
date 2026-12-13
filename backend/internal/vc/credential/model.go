// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package credential implements management (CRUD, persistence, and the REST API)
// of OpenID4VCI credential configurations. The issuer engine in the parent
// openid4vci package reads these configurations on demand via the credentialStoreInterface.
package credential

import tidcredential "github.com/thunder-id/thunderid/pkg/thunderid/services/credential"

// DefaultCredentialFormat is the credential format assumed when none is specified.
const DefaultCredentialFormat = "dc+sd-jwt" //nolint:gosec

// credentialConfigurationRequest is the API request body for create/update. A configuration in a project may
// leave ouId out to be placed in the system organization unit.
type credentialConfigurationRequest struct {
	Handle          string                           `json:"handle"`
	OUID            string                           `json:"ouId"`
	ProjectID       string                           `json:"projectId"`
	Name            string                           `json:"name"`
	Description     string                           `json:"description"`
	Format          string                           `json:"format"`
	VCT             string                           `json:"vct"`
	Claims          []tidcredential.ClaimMapping     `json:"claims"`
	Display         *tidcredential.CredentialDisplay `json:"display"`
	ValiditySeconds *int                             `json:"validitySeconds"`
}

// credentialConfigurationResponse is the API response body.
type credentialConfigurationResponse struct {
	ID              string                           `json:"id"`
	Handle          string                           `json:"handle"`
	OUID            string                           `json:"ouId"`
	OUHandle        string                           `json:"ouHandle,omitempty"`
	ProjectID       string                           `json:"projectId,omitempty"`
	Name            string                           `json:"name,omitempty"`
	Description     string                           `json:"description,omitempty"`
	Format          string                           `json:"format"`
	VCT             string                           `json:"vct"`
	Claims          []tidcredential.ClaimMapping     `json:"claims,omitempty"`
	Display         *tidcredential.CredentialDisplay `json:"display,omitempty"`
	ValiditySeconds *int                             `json:"validitySeconds,omitempty"`
}

// toResponse converts a DTO to its API response shape.
func toResponse(dto tidcredential.CredentialConfigurationDTO) credentialConfigurationResponse {
	return credentialConfigurationResponse(dto)
}

// toConfigSummary projects a full DTO to a list summary.
func toConfigSummary(dto tidcredential.CredentialConfigurationDTO) tidcredential.CredentialConfigurationList {
	return tidcredential.CredentialConfigurationList{
		ID:        dto.ID,
		Handle:    dto.Handle,
		OUID:      dto.OUID,
		OUHandle:  dto.OUHandle,
		ProjectID: dto.ProjectID,
		Format:    dto.Format,
		VCT:       dto.VCT,
		Name:      dto.Name,
	}
}
