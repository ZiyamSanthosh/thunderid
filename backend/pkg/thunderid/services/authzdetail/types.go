// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package authzdetail

import (
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// AuthorizationDetailTypePage is one page of the registered types.
type AuthorizationDetailTypePage struct {
	TotalResults int
	Types        []providers.AuthorizationDetailType
}
