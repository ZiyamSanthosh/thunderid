// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package serverconfig

import (
	"encoding/json"

	tidserverconfig "github.com/thunder-id/thunderid/pkg/thunderid/services/serverconfig"
)

// ServerConfig represents a single server-wide configuration section in the writable (db) layer. Its
// value is the raw JSON persisted to the config database.
type ServerConfig struct {
	Name  tidserverconfig.ConfigName
	Value json.RawMessage
}

// storeLayers is the raw (byte) form returned by the store: the read-only (declarative) and writable
// (db) layers. The service decodes these once and derives the merged value.
type storeLayers struct {
	ReadOnly json.RawMessage
	Writable json.RawMessage
}
