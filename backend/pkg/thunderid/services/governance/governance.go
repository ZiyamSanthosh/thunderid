// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package governance is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package governance

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages account access, such as locking and unlocking accounts.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	AccessHold(ctx context.Context, entityID string) (providers.AccessRefusalReason, *common.ServiceError)
	AdmitAuthenticationStep(
		ctx context.Context,
		entityID string,
		method providers.AuthenticationMethod,
	) (providers.AccessDecision, *common.ServiceError)
	AdmitSignIn(ctx context.Context, entityID string) (providers.AccessDecision, *common.ServiceError)
	EvaluateAccess(
		ctx context.Context,
		entityID string,
		plane providers.AccessPlane,
		method providers.AuthenticationMethod,
	) (providers.AccessDecision, *common.ServiceError)
	ReadAccess(ctx context.Context, entities []providers.Entity) []AccessRead
	ReadEntityAccess(ctx context.Context, entity providers.Entity) AccessRead
	RecordFailure(
		ctx context.Context,
		entityID string,
		plane providers.AccessPlane,
		method providers.AuthenticationMethod,
	) (providers.AccessDecision, *common.ServiceError)
	RecordLogin(ctx context.Context, entityID string) *common.ServiceError
	Suspend(ctx context.Context, entityID string, operatorNote string) *common.ServiceError
	Unlock(ctx context.Context, entityID string) *common.ServiceError
	Unsuspend(ctx context.Context, entityID string) *common.ServiceError
	ValidateSuspend(ctx context.Context, entityID string, operatorNote string) *common.ServiceError
}
