// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package credential is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package credential

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// Service manages verifiable credential configurations.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	CreateCredentialConfiguration(
		ctx context.Context,
		dto *CredentialConfigurationDTO,
	) (*CredentialConfigurationDTO, *common.ServiceError)
	DeleteCredentialConfiguration(ctx context.Context, id string) *common.ServiceError
	GetCredentialConfiguration(ctx context.Context, id string) (*CredentialConfigurationDTO, *common.ServiceError)
	GetCredentialConfigurationByHandle(
		ctx context.Context,
		handle string,
	) (*CredentialConfigurationDTO, *common.ServiceError)
	IsCredentialConfigurationDeclarative(ctx context.Context, id string) (bool, *common.ServiceError)
	ListCredentialConfigurationSummaries(ctx context.Context) ([]CredentialConfigurationList, *common.ServiceError)
	ListCredentialConfigurationSummariesByOUID(
		ctx context.Context,
		ouID string,
	) ([]CredentialConfigurationList, *common.ServiceError)
	ListCredentialConfigurationSummariesByProject(
		ctx context.Context,
		projectID string,
	) ([]CredentialConfigurationList, *common.ServiceError)
	ListCredentialConfigurations(ctx context.Context) ([]CredentialConfigurationDTO, *common.ServiceError)
	UpdateCredentialConfiguration(
		ctx context.Context,
		id string,
		dto *CredentialConfigurationDTO,
	) (*CredentialConfigurationDTO, *common.ServiceError)
}
