// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package notificationtemplate is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package notificationtemplate

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages notification templates.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateTemplate(
		ctx context.Context,
		channel ChannelType,
		request CreateTemplateRequest,
	) (*Template, *common.ServiceError)
	DeleteTemplate(ctx context.Context, channel ChannelType, id string) *common.ServiceError
	GetTemplate(ctx context.Context, channel ChannelType, id string) (*Template, *common.ServiceError)
	GetTemplateByHandle(ctx context.Context, channel ChannelType, handle string) (*Template, *common.ServiceError)
	ListTemplates(
		ctx context.Context,
		channel ChannelType,
		limit int,
		offset int,
	) (*TemplateListResponse, *common.ServiceError)
	ListTemplatesByOUID(
		ctx context.Context,
		channel ChannelType,
		ouID string,
		limit int,
		offset int,
	) (*TemplateListResponse, *common.ServiceError)
	ListTemplatesByProject(
		ctx context.Context,
		channel ChannelType,
		projectID string,
		limit int,
		offset int,
	) (*TemplateListResponse, *common.ServiceError)
	UpdateTemplate(
		ctx context.Context,
		channel ChannelType,
		id string,
		request UpdateTemplateRequest,
	) (*Template, *common.ServiceError)
	ValidateTemplate(ctx context.Context, channel ChannelType, request CreateTemplateRequest) *common.ServiceError
}
