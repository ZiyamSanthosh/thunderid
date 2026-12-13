// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package notificationtemplate

import (
	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
)

// ChannelType is the notification channel a template belongs to.
type ChannelType string

// Notification channels.
const (
	ChannelTypeEmail ChannelType = "email"
	ChannelTypeSMS   ChannelType = "sms"
)

// TemplateContent is the language-neutral content of a template, one common shape for every channel.
// Subject and body are template strings that may embed zero or more placeholders resolved at render
// time: {{t(key)}} (localized text), {{ctx(var)}} (flow-context values), and {{design(token)}} (design
// tokens, body only). Fields that do not apply to a channel are left empty. Persisted as the CONTENT
// JSON column.
type TemplateContent struct {
	Subject string `json:"subject,omitempty" yaml:"subject,omitempty"`
	Body    string `json:"body" yaml:"body"`
}

// TemplateDesign holds a template's design references (email only). Persisted in the DESIGN JSON
// column of NOTIFICATION_TEMPLATE; nil for channels without a design.
type TemplateDesign struct {
	ColorScheme string `json:"colorScheme,omitempty" yaml:"colorScheme,omitempty"`
}

// Template is the full representation of a notification template.
type Template struct {
	ID          string          `json:"id"`
	OUID        string          `json:"ouId"`
	ProjectID   string          `json:"projectId,omitempty"`
	Handle      string          `json:"handle"`
	IsReadOnly  bool            `json:"isReadOnly"`
	DisplayName string          `json:"displayName"`
	Description string          `json:"description,omitempty"`
	Design      *TemplateDesign `json:"design,omitempty"`
	Content     TemplateContent `json:"content"`
}

// TemplateSummary is the list-item representation of a notification template.
type TemplateSummary struct {
	ID          string `json:"id"`
	Handle      string `json:"handle"`
	DisplayName string `json:"displayName"`
	Description string `json:"description,omitempty"`
	ProjectID   string `json:"projectId,omitempty"`
	Self        string `json:"self"`
}

// CreateTemplateRequest is the request body for creating a template. The channel is taken from the
// path, not the body. The handle and ouId are immutable, set only at creation. A template in a project
// may leave ouId out to be placed in the system organization unit.
type CreateTemplateRequest struct {
	// ID is optional and set only by an import, so a template keeps the id it has where it was
	// authored. The API never reads it from the request body. An empty ID is generated.
	ID          string          `json:"-"`
	Handle      string          `json:"handle"`
	OUID        string          `json:"ouId"`
	ProjectID   string          `json:"projectId,omitempty"`
	DisplayName string          `json:"displayName"`
	Description string          `json:"description"`
	Design      *TemplateDesign `json:"design,omitempty"`
	Content     TemplateContent `json:"content"`
}

// UpdateTemplateRequest is the request body for updating a template. The handle is immutable and is
// not part of the body; the template is identified by the id in the path. Without a projectId, the
// template keeps its project.
type UpdateTemplateRequest struct {
	ProjectID   string          `json:"projectId,omitempty"`
	DisplayName string          `json:"displayName"`
	Description string          `json:"description"`
	Design      *TemplateDesign `json:"design,omitempty"`
	Content     TemplateContent `json:"content"`
}

// TemplateListResponse is the paginated response for listing templates of a channel.
type TemplateListResponse struct {
	TotalResults int                `json:"totalResults"`
	StartIndex   int                `json:"startIndex"`
	Count        int                `json:"count"`
	Templates    []TemplateSummary  `json:"templates"`
	Links        []tidservices.Link `json:"links"`
}
