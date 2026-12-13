// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package consent is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package consent

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages user consents.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateConsent(ctx context.Context, consent *ConsentRequest) (*Consent, *common.ServiceError)
	ListPurposes(ctx context.Context, filters PurposeFilter) ([]ConsentPurpose, *common.ServiceError)
	SearchConsents(ctx context.Context, filters ConsentFilter) ([]*Consent, *common.ServiceError)
	UpdateConsent(ctx context.Context, consentID string, consent *ConsentRequest) (*Consent, *common.ServiceError)
}
