// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package connection //nolint:dupl // vonage mirrors twilio's shape, kept distinct per vendor

import (
	ncommon "github.com/thunder-id/thunderid/internal/notification/common"
	tidnotificationsender "github.com/thunder-id/thunderid/pkg/thunderid/services/notificationsender"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// vonageConnectionRequest is the create/update payload for a Vonage SMS connection.
type vonageConnectionRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	OUID        string `json:"ouId,omitempty"`
	APIKey      string `json:"apiKey"`
	APISecret   string `json:"apiSecret"`
	SenderID    string `json:"senderId"`
}

// vonageConnectionResponse is the detail payload for a Vonage connection (secret masked).
type vonageConnectionResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	OUID        string `json:"ouId"`
	Type        string `json:"type"`
	APIKey      string `json:"apiKey,omitempty"`
	APISecret   string `json:"apiSecret,omitempty"`
	SenderID    string `json:"senderId,omitempty"`

	connectionOwnership
}

func vonageToSenderDTO(req vonageConnectionRequest) (*tidnotificationsender.NotificationSenderDTO, error) {
	var props []providers.Property
	var err error
	if props, err = appendProperty(props, ncommon.VonagePropKeyAPIKey, req.APIKey, false); err != nil {
		return nil, err
	}
	if props, err = appendProperty(props, ncommon.VonagePropKeyAPISecret, req.APISecret, true); err != nil {
		return nil, err
	}
	if props, err = appendProperty(props, ncommon.VonagePropKeySenderID, req.SenderID, false); err != nil {
		return nil, err
	}
	return &tidnotificationsender.NotificationSenderDTO{
		Name:        req.Name,
		Description: req.Description,
		OUID:        req.OUID,
		Type:        tidnotificationsender.NotificationSenderTypeMessage,
		Provider:    tidnotificationsender.NotificationProviderTypeVonage,
		Properties:  props,
	}, nil
}

func vonageFromSenderDTO(dto tidnotificationsender.NotificationSenderDTO) (vonageConnectionResponse, error) {
	values, err := propertyValues(dto.Properties)
	if err != nil {
		return vonageConnectionResponse{}, err
	}
	return vonageConnectionResponse{
		ID:          dto.ID,
		Name:        dto.Name,
		Description: dto.Description,
		OUID:        dto.OUID,
		Type:        string(tidnotificationsender.NotificationProviderTypeVonage),
		APIKey:      values[ncommon.VonagePropKeyAPIKey],
		APISecret:   values[ncommon.VonagePropKeyAPISecret],
		SenderID:    values[ncommon.VonagePropKeySenderID],
	}, nil
}
