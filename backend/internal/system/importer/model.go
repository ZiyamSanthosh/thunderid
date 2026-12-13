// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package importer

const (
	operationCreate = "create"
	operationUpdate = "update"
	// operationSkip reports a document this deployment does not hold, such as a project on a server
	// that does not serve projects.
	operationSkip = "skip"

	statusSuccess = "success"
	statusFailed  = "failed"

	operationDelete = "delete"
)
