// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package serverconfig

// ConfigName identifies a server-wide configuration section.
type ConfigName string

const (
	// ConfigNameCORS is the configuration key for runtime-mutable CORS allowed origins.
	ConfigNameCORS ConfigName = "cors"
	// ConfigNameDefaultResourceServer is the configuration key for the default resource server.
	ConfigNameDefaultResourceServer ConfigName = "defaultResourceServer"
	// ConfigNameSession is the configuration key for the SSO session lifetime timeouts.
	ConfigNameSession ConfigName = "session"
	// ConfigNameFlow is the configuration key for the flow defaults.
	ConfigNameFlow ConfigName = "flow"
	// ConfigNameCSP is the configuration key for the deny-first Content-Security-Policy baseline.
	ConfigNameCSP ConfigName = "csp"
	// ConfigNameAccountAccess is the configuration key for the automatic account-lockout policy.
	ConfigNameAccountAccess ConfigName = "accountAccess"
	// ConfigNameNotification is the configuration key for the notification defaults.
	ConfigNameNotification ConfigName = "notification"
	// ConfigNameGateway is the configuration key for how a control plane deploys to its gateways.
	ConfigNameGateway ConfigName = "gateway"
)

// SupportedConfigNames lists all the supported server configuration names.
var SupportedConfigNames = []ConfigName{
	ConfigNameCORS,
	ConfigNameDefaultResourceServer,
	ConfigNameSession,
	ConfigNameFlow,
	ConfigNameCSP,
	ConfigNameAccountAccess,
	ConfigNameNotification,
	ConfigNameGateway,
}

// IsPortable reports whether the section moves with the configuration: it is exported, captured into
// versions and imported. A section that sets how this server itself deploys, such as gateway, stays on
// the server it is set on.
func (n ConfigName) IsPortable() bool {
	return n != ConfigNameGateway
}

// IsValid reports whether the config name is one of the supported values.
func (n ConfigName) IsValid() bool {
	for _, supported := range SupportedConfigNames {
		if n == supported {
			return true
		}
	}
	return false
}

// ServerConfigLayers is the per-section read result with decoded values: the read-only (declarative)
// layer, the writable (configdb) layer, the section's default, and the effective value that lays the
// first two over the default. It is the response body for GET /server-config/{name}; each field
// marshals to JSON via the section's value type.
type ServerConfigLayers struct {
	ReadOnly any `json:"readOnly"`
	Writable any `json:"writable"`
	Default  any `json:"default"`
	Merged   any `json:"merged"`
}

// ConfigUpdater works out a section's next writable layer from the one it holds, decoded as its handler
// decodes it. An error refuses the update as an invalid value.
type ConfigUpdater interface {
	Update(current any) (any, error)
}
