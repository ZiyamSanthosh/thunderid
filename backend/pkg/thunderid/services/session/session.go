// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package session is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package session

import (
	"context"
	"time"
)

// Service manages SSO sessions.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	AbsoluteDeadline(ctx context.Context, sessionID string, now time.Time) (time.Time, bool, error)
	AbsoluteDeadlineForApp(ctx context.Context, sessionID string, appID string, now time.Time) (time.Time, bool, error)
	AbsoluteTimeout(ctx context.Context) time.Duration
	DetachApplication(ctx context.Context, appID string) error
	RecordActivity(ctx context.Context, sessionID string) error
	Terminate(ctx context.Context, handle string, flowID string) (*Session, error)
	TerminateBySubject(ctx context.Context, subjectID string) error
}
