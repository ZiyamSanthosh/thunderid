// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package services holds the types ThunderID's public service packages share, such as pagination links.
package services

// Link represents a pagination link in API responses.
type Link struct {
	Href string `json:"href"`
	Rel  string `json:"rel"`
}
