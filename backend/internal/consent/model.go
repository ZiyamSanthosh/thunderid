// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package consent

import (
	"github.com/thunder-id/thunderid/internal/system/eventbus/audit"
)

// auditedChange is an audit event with the action it records, held together so a change cannot be
// published under an event that names another.
type auditedChange struct {
	event  string
	action audit.Action
}

var (
	consentCreate = auditedChange{audit.EventConsentCreate, audit.ActionCreate}
	consentUpdate = auditedChange{audit.EventConsentUpdate, audit.ActionUpdate}
)
