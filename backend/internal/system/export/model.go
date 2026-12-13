// Copyright 2025 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package export

import (
	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
)

// JSONExportResponse represents the JSON payload returned by the export endpoints.
type JSONExportResponse struct {
	Resources            string `json:"resources"`
	EnvironmentVariables string `json:"environment_variables"`
}

// ExportError represents errors that occurred during export.
//
// Deprecated: Use declarativeresource.ExportError instead.
type ExportError = tidservices.ExportError
