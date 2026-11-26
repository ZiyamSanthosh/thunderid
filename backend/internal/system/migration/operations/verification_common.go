// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"

	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

// targetVerifier classifies one deployment, or the complete store when deploymentID is empty.
type targetVerifier func(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	engine.VerificationResult, error)

// readinessFromVerification blocks on an invalid store and is otherwise ready.
func readinessFromVerification(
	ctx context.Context,
	access engine.ReadAccess,
	verify targetVerifier,
) (engine.ReadinessResult, error) {
	verification, err := verify(ctx, access, "")
	if err != nil {
		return engine.ReadinessResult{}, err
	}
	if verification.State == engine.VerificationInvalid {
		return engine.ReadinessResult{
			State: engine.ReadinessBlocked, Summary: verification.Summary, Findings: verification.Findings,
		}, nil
	}
	return engine.ReadinessResult{State: engine.ReadinessReady, Summary: verification.Summary}, nil
}

func invalidVerification(code, summary string) engine.VerificationResult {
	return engine.VerificationResult{
		State: engine.VerificationInvalid, Summary: summary,
		Findings: []engine.Finding{{Code: code, Message: summary}},
	}
}
