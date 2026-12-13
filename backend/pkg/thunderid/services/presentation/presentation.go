// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package presentation is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package presentation

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages verifiable presentation definitions.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreatePresentationDefinition(
		ctx context.Context,
		dto *PresentationDefinitionDTO,
	) (*PresentationDefinitionDTO, *common.ServiceError)
	DeletePresentationDefinition(ctx context.Context, id string) *common.ServiceError
	GetPresentationDefinition(ctx context.Context, id string) (*PresentationDefinitionDTO, *common.ServiceError)
	GetPresentationDefinitionByHandle(
		ctx context.Context,
		handle string,
	) (*PresentationDefinitionDTO, *common.ServiceError)
	IsPresentationDefinitionDeclarative(ctx context.Context, id string) (bool, *common.ServiceError)
	ListPresentationDefinitionSummaries(ctx context.Context) ([]PresentationDefinitionList, *common.ServiceError)
	ListPresentationDefinitionSummariesByOUID(
		ctx context.Context,
		ouID string,
	) ([]PresentationDefinitionList, *common.ServiceError)
	ListPresentationDefinitionSummariesByProject(
		ctx context.Context,
		projectID string,
	) ([]PresentationDefinitionList, *common.ServiceError)
	ListPresentationDefinitions(ctx context.Context) ([]PresentationDefinitionDTO, *common.ServiceError)
	UpdatePresentationDefinition(
		ctx context.Context,
		id string,
		dto *PresentationDefinitionDTO,
	) (*PresentationDefinitionDTO, *common.ServiceError)
}
