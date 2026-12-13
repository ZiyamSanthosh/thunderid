// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package authzenpdp is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package authzenpdp

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages AuthZEN policy decision point connections.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateAuthZENPDPConnection(
		ctx context.Context,
		request ConnectionRequest,
	) (*AuthZENPDPConnection, *common.ServiceError)
	DeleteAuthZENPDPConnection(ctx context.Context, id string) *common.ServiceError
	GetAuthZENPDP(ctx context.Context, id string) (*AuthZENPDPConnection, *common.ServiceError)
	ListAuthZENPDPs(ctx context.Context) ([]AuthZENPDPConnection, *common.ServiceError)
	ResolveConnectionOU(ctx context.Context, connection *AuthZENPDPConnection) *common.ServiceError
	UpdateAuthZENPDPConnection(
		ctx context.Context,
		id string,
		request ConnectionRequest,
	) (*AuthZENPDPConnection, *common.ServiceError)
}
