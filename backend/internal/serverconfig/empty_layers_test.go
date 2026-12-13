// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package serverconfig

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/thunder-id/thunderid/internal/system/cors"
	tidserverconfig "github.com/thunder-id/thunderid/pkg/thunderid/services/serverconfig"
)

// TestGetConfig_EmptyLayersSerializeToArrays wires the real CORS handler with an empty store and asserts
// that unset layers serialize as [] (not null), consistent with the merged layer.
func TestGetConfig_EmptyLayersSerializeToArrays(t *testing.T) {
	store := newServerConfigStoreInterfaceMock(t)
	store.EXPECT().GetServerConfig(mock.Anything, tidserverconfig.ConfigNameCORS).Return(storeLayers{}, nil)

	svc := newServerConfigService(
		store,
		map[tidserverconfig.ConfigName]ServerConfigHandlerInterface{
			tidserverconfig.ConfigNameCORS: cors.OriginHandler{},
		},
		nil,
		discardingBus{},
		allowingAuthz(t),
		false,
	)

	layers, svcErr := svc.GetConfig(context.Background(), tidserverconfig.ConfigNameCORS)
	require.Nil(t, svcErr)

	out, err := json.Marshal(layers)
	require.NoError(t, err)
	assert.JSONEq(t,
		`{"readOnly":{"allowedOrigins":[]},"writable":{"allowedOrigins":[]},"default":null,`+
			`"merged":{"allowedOrigins":[]}}`,
		string(out))
}
