// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package authzenpdp

import (
	"github.com/thunder-id/thunderid/internal/system/outboundauth"
	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	tidauthzenpdp "github.com/thunder-id/thunderid/pkg/thunderid/services/authzenpdp"
)

// ConnectionResponse is the API representation of an AuthZEN PDP connection.
type ConnectionResponse struct {
	ID                       string                                  `json:"id"`
	Name                     string                                  `json:"name"`
	Description              string                                  `json:"description,omitempty"`
	OUID                     string                                  `json:"ouId"`
	Type                     string                                  `json:"type"`
	Endpoint                 string                                  `json:"endpoint"`
	BatchEndpoint            string                                  `json:"batchEndpoint,omitempty"`
	TimeoutMS                int                                     `json:"timeoutMs"`
	RetryCount               int                                     `json:"retryCount"`
	Authentication           tidservices.Authentication              `json:"authentication"`
	SubjectAttributeMappings []tidauthzenpdp.SubjectAttributeMapping `json:"subjectAttributeMappings,omitempty"`
	// IsOwnedByOU says whether the organization unit reading the connection owns it rather than being shared it.
	// Only a read sets it.
	IsOwnedByOU *bool `json:"isOwnedByOU,omitempty"`
}

// ToResponse converts an internal connection into an API response.
func ToResponse(connection tidauthzenpdp.AuthZENPDPConnection) ConnectionResponse {
	authentication, err := outboundauth.AuthenticationFromProperties(connection.AuthenticationProperties)
	if err != nil {
		authentication = tidservices.Authentication{Type: string(outboundauth.TypeNone)}
	}
	return ConnectionResponse{
		ID: connection.ID, Name: connection.Name, Description: connection.Description, OUID: connection.OUID,
		Type: "authzen-pdp", Endpoint: connection.Endpoint, BatchEndpoint: connection.BatchEndpoint,
		TimeoutMS: connection.TimeoutMS, RetryCount: connection.RetryCount,
		Authentication:           authentication,
		SubjectAttributeMappings: connection.SubjectAttributeMappings,
	}
}
