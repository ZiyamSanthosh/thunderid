// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package authzenpdp

import (
	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// ConnectionRequest is the API representation of an AuthZEN PDP connection request.
type ConnectionRequest struct {
	ID                       string                      `json:"-" yaml:"-"`
	Name                     string                      `json:"name"`
	Description              string                      `json:"description,omitempty"`
	OUID                     string                      `json:"ouId,omitempty"`
	OUHandle                 string                      `json:"-" yaml:"-"`
	Endpoint                 string                      `json:"endpoint"`
	BatchEndpoint            string                      `json:"batchEndpoint,omitempty"`
	TimeoutMS                int                         `json:"timeoutMs,omitempty"`
	RetryCount               *int                        `json:"retryCount,omitempty"`
	Authentication           *tidservices.Authentication `json:"authentication,omitempty"`
	SubjectAttributeMappings []SubjectAttributeMapping   `json:"subjectAttributeMappings,omitempty"`
}

// AuthZENPDPConnection is the internal representation of an AuthZEN PDP connection.
type AuthZENPDPConnection struct {
	ID                       string
	Name                     string
	Description              string
	OUID                     string
	OUHandle                 string
	IsReadOnly               bool
	Endpoint                 string
	BatchEndpoint            string
	TimeoutMS                int
	RetryCount               int
	AuthenticationProperties []providers.Property
	SubjectAttributeMappings []SubjectAttributeMapping
}

// SubjectAttributeMapping maps attributes from a ThunderID entity type to PDP subject attributes.
type SubjectAttributeMapping struct {
	EntityType string                `json:"entityType" yaml:"entityType"`
	Attributes []SubjectAttributeRow `json:"attributes" yaml:"attributes"`
}

// SubjectAttributeRow identifies one subject attribute mapping.
type SubjectAttributeRow struct {
	Attribute    string `json:"attribute" yaml:"attribute"`
	PDPAttribute string `json:"pdpAttribute,omitempty" yaml:"pdpAttribute,omitempty"`
}
