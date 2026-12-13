// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package theme is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package theme

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages themes.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateTheme(ctx context.Context, theme CreateThemeRequestWithID) (*Theme, *common.ServiceError)
	DeleteTheme(ctx context.Context, id string) *common.ServiceError
	GetTheme(ctx context.Context, id string) (*Theme, *common.ServiceError)
	GetThemeList(ctx context.Context, limit int, offset int) (*ThemeList, *common.ServiceError)
	GetThemeListByProject(
		ctx context.Context,
		projectID string,
		limit int,
		offset int,
	) (*ThemeList, *common.ServiceError)
	GetThemeUsages(
		ctx context.Context,
		id string,
		limit int,
		offset int,
	) (*services.DependenciesResponse, *common.ServiceError)
	IsThemeExist(ctx context.Context, id string) (bool, *common.ServiceError)
	UpdateTheme(ctx context.Context, id string, theme UpdateThemeRequest) (*Theme, *common.ServiceError)
}
