// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package outboundauth

import (
	"maps"

	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
)

// ConfigOf maps the wire object onto a configuration. A nil object, such as an omitted block,
// means "authenticates nothing".
func ConfigOf(a *tidservices.Authentication) Config {
	if a == nil {
		return Config{Type: TypeNone}
	}

	// An unrecognized type is passed through rather than normalized, so Validate rejects it
	// with a descriptive error instead of the configuration silently becoming "none".
	authType := Type(a.Type)
	if parsed, ok := ParseType(a.Type); ok {
		authType = parsed
	}

	return Config{Type: authType, Properties: maps.Clone(a.Properties)}
}

// AuthenticationFromValues rebuilds the wire object from an already-resolved property-key to
// value map. Callers pass the masked map their read path produced, so a secret cannot be read
// back in plain text through this function.
func AuthenticationFromValues(values map[string]string) tidservices.Authentication {
	cfg := FromValues(values)

	authType := cfg.Type
	if authType == "" {
		authType = TypeNone
	}

	return tidservices.Authentication{
		Type:       string(authType),
		Properties: cfg.Properties,
	}
}
