// Copyright 2025 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package common

// ChannelType defines the type of communication channel.
type ChannelType string

const (
	// ChannelTypeSMS represents the SMS channel.
	ChannelTypeSMS ChannelType = "sms"
	// ChannelTypeEmail represents the email channel.
	ChannelTypeEmail ChannelType = "email"
)

// OTPVerifyStatus defines the status of OTP verification.
type OTPVerifyStatus string

const (
	// OTPVerifyStatusVerified indicates a successful OTP verification.
	OTPVerifyStatusVerified OTPVerifyStatus = "VERIFIED"
	// OTPVerifyStatusInvalid indicates the code presented did not match the one issued.
	OTPVerifyStatusInvalid OTPVerifyStatus = "INVALID"
	// OTPVerifyStatusExpired indicates the code had expired, so it was not compared.
	OTPVerifyStatusExpired OTPVerifyStatus = "EXPIRED"
)

const (
	// VonagePropKeyAPIKey is the property key for the Vonage API key.
	VonagePropKeyAPIKey = "api_key"
	// VonagePropKeyAPISecret is the property key for the Vonage API secret.
	VonagePropKeyAPISecret = "api_secret"
	// VonagePropKeySenderID is the property key for the Vonage sender ID.
	VonagePropKeySenderID = "sender_id"
)

const (
	// TwilioPropKeyAccountSID is the property key for the Twilio account SID.
	TwilioPropKeyAccountSID = "account_sid"
	// TwilioPropKeyAuthToken is the property key for the Twilio auth token.
	TwilioPropKeyAuthToken = "auth_token"
	// TwilioPropKeySenderID is the property key for the Twilio sender ID.
	TwilioPropKeySenderID = "sender_id"
)

const (
	// CustomPropKeyURL is the property key for the custom URL.
	CustomPropKeyURL = "url"
	// CustomPropKeyHTTPMethod is the property key for the HTTP method.
	CustomPropKeyHTTPMethod = "http_method"
	// CustomPropKeyHTTPHeaders is the property key for custom-provider HTTP headers.
	CustomPropKeyHTTPHeaders = "http_headers"
	// CustomPropKeyContentType is the property key for the content type.
	CustomPropKeyContentType = "content_type"
)

const (
	// SMTPPropKeyHost is the property key for the SMTP host.
	SMTPPropKeyHost = "host"
	// SMTPPropKeyPort is the property key for the SMTP port.
	SMTPPropKeyPort = "port"
	// SMTPPropKeyFromAddress is the property key for the SMTP from address.
	SMTPPropKeyFromAddress = "from_address"
	// SMTPPropKeyFromName is the property key for the display name shown beside the from
	// address in the From header. Optional: without it the From header carries the bare address.
	SMTPPropKeyFromName = "from_name"
	// SMTPPropKeyTLS is the property key for the SMTP TLS mode.
	SMTPPropKeyTLS = "tls"
)

// TLSMode defines how the transport to an SMTP server is secured.
type TLSMode string

const (
	// TLSModeNone sends over a plaintext connection.
	TLSModeNone TLSMode = "none"
	// TLSModeSTARTTLS upgrades a plaintext connection with the STARTTLS command.
	TLSModeSTARTTLS TLSMode = "starttls"
	// TLSModeImplicit dials a TLS connection directly (SMTPS).
	TLSModeImplicit TLSMode = "implicit"
)

const (
	// SenderPropertySupportedChannels is the property key for the supported channels.
	SenderPropertySupportedChannels = "supported_channels"
)
