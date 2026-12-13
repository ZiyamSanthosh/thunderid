// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package notificationsender

import (
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// NotificationSenderType defines the type of notification sender.
type NotificationSenderType string

const (
	// NotificationSenderTypeMessage represents a message notification sender.
	NotificationSenderTypeMessage NotificationSenderType = "MESSAGE"
	// NotificationSenderTypeEmail represents an email notification sender.
	NotificationSenderTypeEmail NotificationSenderType = "EMAIL"
)

// NotificationProviderType defines the type of messaging provider.
type NotificationProviderType string

const (
	// NotificationProviderTypeVonage represents the Vonage messaging provider.
	NotificationProviderTypeVonage NotificationProviderType = "vonage"
	// NotificationProviderTypeTwilio represents the Twilio messaging provider.
	NotificationProviderTypeTwilio NotificationProviderType = "twilio"
	// NotificationProviderTypeCustom represents a custom messaging provider.
	NotificationProviderTypeCustom NotificationProviderType = "custom"
	// NotificationProviderTypeSMTP represents the SMTP email provider.
	NotificationProviderTypeSMTP NotificationProviderType = "smtp"
)

// NotificationSenderDTO represents the data transfer object for a notification sender.
type NotificationSenderDTO struct {
	ID          string                   `yaml:"id,omitempty"`
	Name        string                   `yaml:"name"`
	Description string                   `yaml:"description,omitempty"`
	Type        NotificationSenderType   `yaml:"-"`
	OUID        string                   `yaml:"ouId,omitempty"`
	OUHandle    string                   `yaml:"ouHandle,omitempty"`
	Provider    NotificationProviderType `yaml:"provider"`
	Properties  []providers.Property     `yaml:"properties,omitempty"`
}
