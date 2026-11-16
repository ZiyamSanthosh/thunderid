// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/thunder-id/thunderid/internal/system/config"
	"github.com/thunder-id/thunderid/internal/system/migration/current"
)

func writeDeclarativeEntityTypeFile(t *testing.T, directory, name, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(directory, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600))
}

func useServerHome(t *testing.T, serverHome string) {
	t.Helper()
	config.ResetServerRuntime()
	require.NoError(t, config.InitializeServerRuntime(serverHome, &config.Config{}))
	t.Cleanup(config.ResetServerRuntime)
}

func listDeclarativeEntityTypes(t *testing.T) []current.DeclarativeEntityType {
	t.Helper()
	lister, err := newDeclarativeEntityTypesProvider()()
	require.NoError(t, err)
	listed, err := lister.ListDeclarativeEntityTypes(context.Background())
	require.NoError(t, err)
	return listed
}

func TestDeclarativeEntityTypeListerReadsTypesOfBothCategories(t *testing.T) {
	serverHome := t.TempDir()
	userTypes := filepath.Join(serverHome, "config", "resources", "user_types")
	writeDeclarativeEntityTypeFile(t, userTypes, "customer.yaml", `resource_type: user_type
id: 0199a123-4711-7abc-8def-0123456789a1
category: user
handle: customer
displayName: Customer
ouHandle: default
schema:
  email:
    type: string
  sub:
    type: string
`)
	// A document without a category is a user type, and the schema may be a JSON string.
	writeDeclarativeEntityTypeFile(t, userTypes, "person.yaml", `resource_type: user_type
id: 0199a123-4711-7abc-8def-0123456789a2
handle: person
displayName: Person
ouHandle: default
schema: '{"email":{"type":"string"},"name":{"type":"string"}}'
`)
	writeDeclarativeEntityTypeFile(t, userTypes, "bot.yaml", `resource_type: user_type
id: 0199a123-4711-7abc-8def-0123456789a3
category: agent
handle: bot
displayName: Bot
ouHandle: agents
schema:
  name:
    type: string
`)
	useServerHome(t, serverHome)

	assert.Equal(t, []current.DeclarativeEntityType{
		{Category: "user", Handle: "customer", DisplayName: "Customer", DeclaresSubAttribute: true},
		// A name attribute only counts for agents.
		{Category: "user", Handle: "person", DisplayName: "Person"},
		{Category: "agent", Handle: "bot", DisplayName: "Bot", SupportsNameAttribute: true},
	}, listDeclarativeEntityTypes(t))
}

func TestDeclarativeEntityTypeListerOrdersUsersBeforeAgentsThenByHandle(t *testing.T) {
	serverHome := t.TempDir()
	userTypes := filepath.Join(serverHome, "config", "resources", "user_types")
	for name, content := range map[string]string{
		"a.yaml": "id: 1\ncategory: agent\nhandle: alpha\ndisplayName: A\n",
		"b.yaml": "id: 2\ncategory: user\nhandle: zulu\ndisplayName: Z\n",
		"c.yaml": "id: 3\ncategory: user\nhandle: bravo\ndisplayName: B\n",
		"d.yaml": "id: 4\ncategory: agent\nhandle: charlie\ndisplayName: C\n",
	} {
		writeDeclarativeEntityTypeFile(t, userTypes, name, content)
	}
	useServerHome(t, serverHome)

	listed := listDeclarativeEntityTypes(t)

	var order []string
	for _, entityType := range listed {
		order = append(order, entityType.Category+":"+entityType.Handle)
	}
	assert.Equal(t, []string{"user:bravo", "user:zulu", "agent:alpha", "agent:charlie"}, order)
}

func TestDeclarativeEntityTypeListerReadsMultiDocumentFileInResourcesRoot(t *testing.T) {
	serverHome := t.TempDir()
	writeDeclarativeEntityTypeFile(t, filepath.Join(serverHome, "config", "resources"), "resources.yaml",
		`resource_type: user_type
id: 1
handle: customer
displayName: Customer
schema:
  sub:
    type: string
---
resource_type: organization_unit
id: 2
handle: default
name: Default
---
resource_type: user_type
id: 3
category: agent
handle: bot
displayName: Bot
schema:
  name:
    type: string
`)
	useServerHome(t, serverHome)

	assert.Equal(t, []current.DeclarativeEntityType{
		{Category: "user", Handle: "customer", DisplayName: "Customer", DeclaresSubAttribute: true},
		{Category: "agent", Handle: "bot", DisplayName: "Bot", SupportsNameAttribute: true},
	}, listDeclarativeEntityTypes(t))
}

func TestDeclarativeEntityTypeListerWithoutResourceFilesListsNothing(t *testing.T) {
	useServerHome(t, t.TempDir())

	assert.Empty(t, listDeclarativeEntityTypes(t))
}

func TestDeclarativeEntityTypeListerReportsInvalidDocument(t *testing.T) {
	serverHome := t.TempDir()
	writeDeclarativeEntityTypeFile(t, filepath.Join(serverHome, "config", "resources", "user_types"), "bad.yaml",
		"id: 1\ncategory: robot\nhandle: bad\ndisplayName: Bad\n")
	useServerHome(t, serverHome)

	lister, err := newDeclarativeEntityTypesProvider()()
	require.NoError(t, err)
	_, err = lister.ListDeclarativeEntityTypes(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), `invalid category "robot"`)
}

func TestParseDeclarativeEntityType(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     current.DeclarativeEntityType
		wantErr  string
	}{
		{
			name:     "agent name must be a string",
			document: "id: 1\ncategory: agent\nhandle: bot\ndisplayName: Bot\nschema:\n  name:\n    type: number\n",
			want:     current.DeclarativeEntityType{Category: "agent", Handle: "bot", DisplayName: "Bot"},
		},
		{
			name:     "no schema declares no attributes",
			document: "id: 1\ncategory: agent\nhandle: bot\ndisplayName: Bot\n",
			want:     current.DeclarativeEntityType{Category: "agent", Handle: "bot", DisplayName: "Bot"},
		},
		{
			name:     "schema as a JSON string",
			document: "id: 1\nhandle: person\ndisplayName: P\nschema: '{\"sub\":{\"type\":\"string\"}}'\n",
			want: current.DeclarativeEntityType{
				Category: "user", Handle: "person", DisplayName: "P", DeclaresSubAttribute: true,
			},
		},
		{
			name:     "schema string that is not JSON",
			document: "id: 1\nhandle: person\ndisplayName: P\nschema: 'not json'\n",
			wantErr:  "schema is not valid JSON",
		},
		{
			name:     "schema that is not an attribute map",
			document: "id: 1\nhandle: person\ndisplayName: P\nschema: '[1,2]'\n",
			wantErr:  "inspect schema",
		},
		{
			name:     "invalid YAML",
			document: "id: [unterminated",
			wantErr:  "yaml",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := parseDeclarativeEntityType([]byte(test.document))
			if test.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), test.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.want, parsed.(*declarativeEntityTypeEntry).entityType)
		})
	}
}

func TestDeclarativeEntityTypeCollectorRejectsUnexpectedType(t *testing.T) {
	require.Error(t, (&declarativeEntityTypeCollector{}).Create("id", "not an entity type"))
}
