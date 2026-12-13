// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package i18n is the public interface to a ThunderID service. Get the running service from a
// ThunderID instance. ThunderID uses these types internally too.
package i18n

import (
	"context"

	"github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// Service manages translations.
// Calls are authorized from the caller in ctx; for trusted host code, use thunderid.AsSystem.
type Service interface {
	ClearTranslationOverrideForKey(
		ctx context.Context,
		language string,
		namespace string,
		key string,
	) *common.ServiceError
	ClearTranslationOverrides(ctx context.Context, language string) *common.ServiceError
	DeleteTranslationsByKey(ctx context.Context, namespace string, key string) *common.ServiceError
	DeleteTranslationsByNamespace(ctx context.Context, namespace string) *common.ServiceError
	GetTranslationsByKeys(
		ctx context.Context,
		namespace string,
		keys []string,
	) (map[string]map[string]string, *common.ServiceError)
	GetTranslationsByNamespace(
		ctx context.Context,
		namespace string,
	) (map[string]map[string]string, *common.ServiceError)
	ListLanguages(ctx context.Context) ([]string, *common.ServiceError)
	ResolveTranslations(
		ctx context.Context,
		language string,
		namespace string,
	) (*providers.LanguageTranslationsResponse, *common.ServiceError)
	ResolveTranslationsForKey(
		ctx context.Context,
		language string,
		namespace string,
		key string,
	) (*TranslationResponse, *common.ServiceError)
	SetTranslationOverrideForKey(
		ctx context.Context,
		language string,
		namespace string,
		key string,
		value string,
	) (*TranslationResponse, *common.ServiceError)
	SetTranslationOverrides(
		ctx context.Context,
		language string,
		translations map[string]map[string]string,
	) (*providers.LanguageTranslationsResponse, *common.ServiceError)
	SetTranslationOverridesForNamespace(
		ctx context.Context,
		namespace string,
		entries map[string]map[string]string,
	) *common.ServiceError
}
