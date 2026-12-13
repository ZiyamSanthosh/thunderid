// Copyright 2025 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package common contains the common models and constants for notification package.
package common

// MessageData holds the channel-agnostic payload for sending a message notification.
type MessageData struct {
	Recipient string
	Body      string
}

// EmailData holds the payload for sending an email notification.
type EmailData struct {
	To      []string
	CC      []string
	BCC     []string
	Subject string
	Body    string
	IsHTML  bool
}

// VerifyOTPDTO represents the service layer data structure for verifying an OTP.
type VerifyOTPDTO struct {
	SessionToken string
	OTPCode      string
}

// VerifyOTPResultDTO represents the service layer result for OTP verify operation.
type VerifyOTPResultDTO struct {
	Status        OTPVerifyStatus
	Recipient     string
	RecipientAttr string
}

// OTPConfig holds optional OTP generation overrides.
// Nil pointer = use server default.
type OTPConfig struct {
	Length                *int
	UseNumericOnly        *bool
	ValidityPeriodSeconds *int
}
