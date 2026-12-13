// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package notificationsender is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package notificationsender

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderid/services"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages notification senders.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateSender(ctx context.Context, sender NotificationSenderDTO) (*NotificationSenderDTO, *common.ServiceError)
	DeleteSender(ctx context.Context, id string) *common.ServiceError
	GetSender(ctx context.Context, id string) (*NotificationSenderDTO, *common.ServiceError)
	GetSenderByName(ctx context.Context, name string) (*NotificationSenderDTO, *common.ServiceError)
	GetSenderUsages(ctx context.Context, id string) (*services.DependenciesResponse, *common.ServiceError)
	ListSenders(ctx context.Context) ([]NotificationSenderDTO, *common.ServiceError)
	ListSendersByType(
		ctx context.Context,
		senderType NotificationSenderType,
	) ([]NotificationSenderDTO, *common.ServiceError)
	ResolveSenderOU(ctx context.Context, sender *NotificationSenderDTO) *common.ServiceError
	UpdateSender(
		ctx context.Context,
		id string,
		sender NotificationSenderDTO,
	) (*NotificationSenderDTO, *common.ServiceError)
}
