// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package thememgt

import (
	"net/http"
	"testing"

	tidtheme "github.com/thunder-id/thunderid/pkg/thunderid/services/theme"
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/thunder-id/thunderid/internal/system/config"
)

// Test Suite
type ThemeInitTestSuite struct {
	suite.Suite
}

func TestThemeInitTestSuite(t *testing.T) {
	suite.Run(t, new(ThemeInitTestSuite))
}

// Test registerRoutes does not panic
func (suite *ThemeInitTestSuite) TestRegisterRoutes() {
	mux := http.NewServeMux()
	mockSvc := &mockThemeService{
		getThemeListFunc: func(limit, offset int) (*tidtheme.ThemeList, *tidcommon.ServiceError) {
			return &tidtheme.ThemeList{Themes: []tidtheme.Theme{}, Links: []tidtheme.Link{}}, nil
		},
		createThemeFunc: func(theme tidtheme.CreateThemeRequestWithID) (*tidtheme.Theme, *tidcommon.ServiceError) {
			return &tidtheme.Theme{}, nil
		},
		getThemeFunc: func(id string) (*tidtheme.Theme, *tidcommon.ServiceError) {
			return &tidtheme.Theme{}, nil
		},
		updateThemeFunc: func(id string, theme tidtheme.UpdateThemeRequest) (*tidtheme.Theme, *tidcommon.ServiceError) {
			return &tidtheme.Theme{}, nil
		},
		deleteThemeFunc: func(id string) *tidcommon.ServiceError {
			return nil
		},
		isThemeExistFunc: func(id string) (bool, *tidcommon.ServiceError) {
			return false, nil
		},
	}

	handler := newThemeMgtHandler(mockSvc)

	// Verify registerRoutes does not panic
	assert.NotPanics(suite.T(), func() {
		registerRoutes(mux, handler)
	})
}

func (suite *ThemeInitTestSuite) TestInitializeStore_CompositeMode() {
	// Initialize runtime with temp home
	tempDir := suite.T().TempDir()
	config.ResetServerRuntime()
	err := config.InitializeServerRuntime(tempDir, &config.Config{})
	suite.Require().NoError(err)

	runtime := config.GetServerRuntime()
	runtime.Config.Theme.Store = "composite"

	store, err := initializeStore()

	suite.NoError(err)
	_, ok := store.(*compositeThemeStore)
	suite.True(ok)
}

func (suite *ThemeInitTestSuite) TestInitializeStore_DeclarativeMode() {
	// Initialize runtime with temp home
	tempDir := suite.T().TempDir()
	config.ResetServerRuntime()
	err := config.InitializeServerRuntime(tempDir, &config.Config{})
	suite.Require().NoError(err)

	runtime := config.GetServerRuntime()
	runtime.Config.Theme.Store = "declarative"

	store, err := initializeStore()

	suite.NoError(err)
	_, ok := store.(*themeFileBasedStore)
	suite.True(ok)
}

func (suite *ThemeInitTestSuite) TestInitialize_RefusesANilEventBus() {
	service, exporter, err := Initialize(http.NewServeMux(), nil, nil, nil, nil)

	suite.ErrorIs(err, errNilEventBus)
	suite.Nil(service)
	suite.Nil(exporter)
}
