// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package importer is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package importer

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service imports resources from declarative definitions.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	DeleteResource(ctx context.Context, request *DeleteResourceRequest) (*DeleteResourceResponse, *common.ServiceError)
	ImportResources(ctx context.Context, request *ImportRequest) (*ImportResponse, *common.ServiceError)
}
