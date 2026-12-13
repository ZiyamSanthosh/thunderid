// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package layout is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package layout

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages layouts.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateLayout(ctx context.Context, layout CreateLayoutRequestWithID) (*Layout, *common.ServiceError)
	DeleteLayout(ctx context.Context, id string) *common.ServiceError
	GetLayout(ctx context.Context, id string) (*Layout, *common.ServiceError)
	GetLayoutList(ctx context.Context, limit int, offset int) (*LayoutList, *common.ServiceError)
	GetLayoutListByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
	) (*LayoutList, *common.ServiceError)
	GetLayoutUsages(
		ctx context.Context,
		id string,
		limit int,
		offset int,
	) (*services.DependenciesResponse, *common.ServiceError)
	IsLayoutExist(ctx context.Context, id string) (bool, *common.ServiceError)
	UpdateLayout(ctx context.Context, id string, layout UpdateLayoutRequest) (*Layout, *common.ServiceError)
}
