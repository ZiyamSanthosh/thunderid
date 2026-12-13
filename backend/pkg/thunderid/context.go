// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package thunderid

import (
	"context"

	"github.com/thunder-id/thunderid/internal/system/security"
)

// AsSystem returns a context for trusted host logic: services skip their caller checks for it. Use it only
// for calls the host makes on its own authority, never on behalf of an unauthenticated request.
func AsSystem(ctx context.Context) context.Context {
	return security.WithRuntimeContext(ctx)
}
