// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package httpconnection is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package httpconnection

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages HTTP connections to external services.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateHTTPConnection(ctx context.Context, connection HTTPConnection) (*HTTPConnection, *common.ServiceError)
	DeleteHTTPConnection(ctx context.Context, id string) *common.ServiceError
	GetHTTPConnection(ctx context.Context, id string) (*HTTPConnection, *common.ServiceError)
	GetHTTPConnectionUsages(ctx context.Context, id string) (*services.DependenciesResponse, *common.ServiceError)
	GetResolvedConnection(ctx context.Context, id string) (*ResolvedHTTPConnection, *common.ServiceError)
	ListHTTPConnections(ctx context.Context) ([]HTTPConnection, *common.ServiceError)
	ResolveConnectionOU(ctx context.Context, connection *HTTPConnection) *common.ServiceError
	UpdateHTTPConnection(
		ctx context.Context,
		id string,
		connection HTTPConnection,
	) (*HTTPConnection, *common.ServiceError)
	ValidateHTTPConnection(ctx context.Context, connection *HTTPConnection) *common.ServiceError
	ValidateHTTPConnectionCreate(ctx context.Context, connection *HTTPConnection) *common.ServiceError
	ValidateHTTPConnectionUpdate(
		ctx context.Context,
		existing *HTTPConnection,
		connection *HTTPConnection,
	) *common.ServiceError
}
