// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package connection //nolint:dupl // twilio mirrors vonage's shape, kept distinct per vendor

import (
	ncommon "github.com/thunder-id/thunderid/internal/notification/common"
	tidnotificationsender "github.com/thunder-id/thunderid/pkg/thunderid/services/notificationsender"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// twilioConnectionRequest is the create/update payload for a Twilio SMS connection.
type twilioConnectionRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	OUID        string `json:"ouId,omitempty"`
	AccountSID  string `json:"accountSid"`
	AuthToken   string `json:"authToken"`
	SenderID    string `json:"senderId"`
}

// twilioConnectionResponse is the detail payload for a Twilio connection (secret masked).
type twilioConnectionResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	OUID        string `json:"ouId"`
	Type        string `json:"type"`
	AccountSID  string `json:"accountSid,omitempty"`
	AuthToken   string `json:"authToken,omitempty"`
	SenderID    string `json:"senderId,omitempty"`

	connectionOwnership
}

func twilioToSenderDTO(req twilioConnectionRequest) (*tidnotificationsender.NotificationSenderDTO, error) {
	var props []providers.Property
	var err error
	if props, err = appendProperty(props, ncommon.TwilioPropKeyAccountSID, req.AccountSID, false); err != nil {
		return nil, err
	}
	if props, err = appendProperty(props, ncommon.TwilioPropKeyAuthToken, req.AuthToken, true); err != nil {
		return nil, err
	}
	if props, err = appendProperty(props, ncommon.TwilioPropKeySenderID, req.SenderID, false); err != nil {
		return nil, err
	}
	return &tidnotificationsender.NotificationSenderDTO{
		Name:        req.Name,
		Description: req.Description,
		OUID:        req.OUID,
		Type:        tidnotificationsender.NotificationSenderTypeMessage,
		Provider:    tidnotificationsender.NotificationProviderTypeTwilio,
		Properties:  props,
	}, nil
}

func twilioFromSenderDTO(dto tidnotificationsender.NotificationSenderDTO) (twilioConnectionResponse, error) {
	values, err := propertyValues(dto.Properties)
	if err != nil {
		return twilioConnectionResponse{}, err
	}
	return twilioConnectionResponse{
		ID:          dto.ID,
		Name:        dto.Name,
		Description: dto.Description,
		OUID:        dto.OUID,
		Type:        string(tidnotificationsender.NotificationProviderTypeTwilio),
		AccountSID:  values[ncommon.TwilioPropKeyAccountSID],
		AuthToken:   values[ncommon.TwilioPropKeyAuthToken],
		SenderID:    values[ncommon.TwilioPropKeySenderID],
	}, nil
}
