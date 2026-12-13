// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package serverconfig is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package serverconfig

import (
	"context"
	"encoding/json/jsontext"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages server-wide configuration sections.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	GetConfig(ctx context.Context, name ConfigName) (ServerConfigLayers, *common.ServiceError)
	GetMergedConfig(ctx context.Context, name string) (any, *common.ServiceError)
	GetReadOnlyConfig(ctx context.Context, name string) (any, *common.ServiceError)
	GetWritableConfig(ctx context.Context, name string) (any, *common.ServiceError)
	ListConfigNames(ctx context.Context) ([]ConfigName, *common.ServiceError)
	SetConfig(ctx context.Context, name ConfigName, value jsontext.Value) *common.ServiceError
	UpdateConfig(ctx context.Context, name ConfigName, updater ConfigUpdater) *common.ServiceError
}
