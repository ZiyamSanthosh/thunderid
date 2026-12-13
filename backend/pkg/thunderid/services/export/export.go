// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package export is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package export

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service exports resources as declarative definitions.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	ExportResources(ctx context.Context, request *ExportRequest) (*ExportResponse, *common.ServiceError)
	PlaceholderValues(
		ctx context.Context,
		resourceType string,
		resource interface{},
	) (map[string]string, map[string]string, error)
	ReadResources(ctx context.Context, request *ExportRequest) (*ExportResponse, *common.ServiceError)
}
