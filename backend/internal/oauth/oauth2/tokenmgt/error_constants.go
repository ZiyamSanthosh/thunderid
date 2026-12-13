// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package tokenmgt

import (
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

var (
	// ErrorInvalidRequest is the error returned when a required token, token family or user identifier is empty.
	ErrorInvalidRequest = tidcommon.ServiceError{
		Type: tidcommon.ClientErrorType,
		Code: "TKM-1001",
		Error: tidcommon.I18nMessage{
			Key:          "error.tokenmgtservice.invalid_request",
			DefaultValue: "Invalid request",
		},
		ErrorDescription: tidcommon.I18nMessage{
			Key:          "error.tokenmgtservice.invalid_request_description",
			DefaultValue: "The {{param(field)}} must not be empty",
		},
	}
	// ErrorInvalidToken is the error returned when an access token fails validation.
	ErrorInvalidToken = tidcommon.ServiceError{
		Type: tidcommon.ClientErrorType,
		Code: "TKM-1002",
		Error: tidcommon.I18nMessage{
			Key:          "error.tokenmgtservice.invalid_token",
			DefaultValue: "Invalid token",
		},
		ErrorDescription: tidcommon.I18nMessage{
			Key:          "error.tokenmgtservice.invalid_token_description",
			DefaultValue: "The access token is malformed, expired, revoked or was not issued by this server",
		},
	}
)
