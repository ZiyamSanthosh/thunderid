// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package serverconfig

import (
	"testing"

	"github.com/stretchr/testify/assert"

	tidserverconfig "github.com/thunder-id/thunderid/pkg/thunderid/services/serverconfig"
)

func TestDefaultResourceServerConfigNameSupported(t *testing.T) {
	assert.Equal(
		t,
		tidserverconfig.ConfigName("defaultResourceServer"),
		tidserverconfig.ConfigNameDefaultResourceServer,
	)
	assert.True(t, tidserverconfig.ConfigNameDefaultResourceServer.IsValid())
	assert.Contains(t, tidserverconfig.SupportedConfigNames, tidserverconfig.ConfigNameDefaultResourceServer)
}

func TestAccountAccessConfigNameSupported(t *testing.T) {
	assert.Equal(t, tidserverconfig.ConfigName("accountAccess"), tidserverconfig.ConfigNameAccountAccess)
	assert.True(t, tidserverconfig.ConfigNameAccountAccess.IsValid())
	assert.Contains(t, tidserverconfig.SupportedConfigNames, tidserverconfig.ConfigNameAccountAccess)
}

func TestNotificationConfigNameSupported(t *testing.T) {
	assert.Equal(t, tidserverconfig.ConfigName("notification"), tidserverconfig.ConfigNameNotification)
	assert.True(t, tidserverconfig.ConfigNameNotification.IsValid())
	assert.Contains(t, tidserverconfig.SupportedConfigNames, tidserverconfig.ConfigNameNotification)
}

func TestOnlyGatewayStaysOnTheServer(t *testing.T) {
	for _, name := range tidserverconfig.SupportedConfigNames {
		assert.Equal(t, name != tidserverconfig.ConfigNameGateway, name.IsPortable(), string(name))
	}
}
