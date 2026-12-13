// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package variable is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package variable

import (
	"context"
	"time"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages variables and secrets referenced by configuration.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateVariable(ctx context.Context, request VariableRequest) (*Variable, *common.ServiceError)
	DeleteVariable(ctx context.Context, name string) *common.ServiceError
	DeleteVariables(ctx context.Context, names []string, unchangedFor time.Duration) ([]string, *common.ServiceError)
	GetVariable(ctx context.Context, name string) (*Variable, *common.ServiceError)
	ListVariables(ctx context.Context, q ListQuery) (*VariableListResponse, *common.ServiceError)
	UpdateVariable(
		ctx context.Context,
		name string,
		request VariableUpdateRequest,
	) (*Variable, bool, *common.ServiceError)
}
