// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package declarative reads the resources that are defined in declarative resource files and have no database
// row, so the migration operations that need them can look them up. It is the only migration package that knows
// the server's resource file formats and loader; the engine, operations and releases import none of that.
package declarative

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"

	declarativeresource "github.com/thunder-id/thunderid/internal/system/declarative_resource"
	"github.com/thunder-id/thunderid/internal/system/migration/current"
)

const (
	declarativeEntityTypeCategoryUser  = "user"
	declarativeEntityTypeCategoryAgent = "agent"
)

// NewEntityTypesProvider returns a lazy provider of the read-only entity types defined in
// declarative resource files. The files are only read when an operation first asks for them, so phases and
// commands that do not need the entity types never load the resource files.
func NewEntityTypesProvider() func() (current.DeclarativeEntityTypes, error) {
	return func() (current.DeclarativeEntityTypes, error) {
		return declarativeEntityTypeLister{}, nil
	}
}

type declarativeEntityTypeLister struct{}

// ListDeclarativeEntityTypes reads every entity type document the declarative loader would read, in the same
// order of precedence, and keeps only what the migration needs from each. Users and agents come first in that
// order, each sorted by handle, so the result does not depend on file order.
func (declarativeEntityTypeLister) ListDeclarativeEntityTypes(
	_ context.Context,
) ([]current.DeclarativeEntityType, error) {
	collector := &declarativeEntityTypeCollector{}
	loader := declarativeresource.NewResourceLoader(declarativeresource.ResourceConfig{
		ResourceType:  "EntityType",
		DirectoryName: "user_types",
		Parser:        parseDeclarativeEntityType,
		IDExtractor: func(dto interface{}) string {
			if entry, ok := dto.(*declarativeEntityTypeEntry); ok {
				return entry.id
			}
			return ""
		},
	}, collector)
	if err := loader.LoadResources(); err != nil {
		return nil, fmt.Errorf("read declarative entity types: %w", err)
	}
	sort.SliceStable(collector.entityTypes, func(i, j int) bool {
		left, right := collector.entityTypes[i], collector.entityTypes[j]
		if left.Category != right.Category {
			return left.Category == declarativeEntityTypeCategoryUser
		}
		return left.Handle < right.Handle
	})
	return collector.entityTypes, nil
}

type declarativeEntityTypeEntry struct {
	id         string
	entityType current.DeclarativeEntityType
}

// parseDeclarativeEntityType reads one entity type document. A document without a category is a user type.
// The schema is either an inline object or a JSON string.
func parseDeclarativeEntityType(data []byte) (interface{}, error) {
	var document struct {
		ID          string      `yaml:"id"`
		Category    string      `yaml:"category"`
		Handle      string      `yaml:"handle"`
		DisplayName string      `yaml:"displayName"`
		Schema      interface{} `yaml:"schema"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	category := document.Category
	if category == "" {
		category = declarativeEntityTypeCategoryUser
	}
	if category != declarativeEntityTypeCategoryUser && category != declarativeEntityTypeCategoryAgent {
		return nil, fmt.Errorf("entity type %q has invalid category %q", document.Handle, category)
	}
	schema, err := declarativeEntityTypeSchema(document.Schema)
	if err != nil {
		return nil, fmt.Errorf("read schema of entity type %q: %w", document.Handle, err)
	}
	attributes, err := declarativeEntityTypeAttributes(schema)
	if err != nil {
		return nil, fmt.Errorf("inspect schema of entity type %q: %w", document.Handle, err)
	}
	_, declaresSub := attributes["sub"]
	return &declarativeEntityTypeEntry{
		id: document.ID,
		entityType: current.DeclarativeEntityType{
			Category:    category,
			Handle:      document.Handle,
			DisplayName: document.DisplayName,
			SupportsNameAttribute: category == declarativeEntityTypeCategoryAgent &&
				attributes["name"].Type == "string",
			DeclaresSubAttribute: declaresSub,
		},
	}, nil
}

// declarativeEntityTypeSchema returns the schema of a document as JSON. An entity type without a schema has none.
func declarativeEntityTypeSchema(value interface{}) (json.RawMessage, error) {
	switch schema := value.(type) {
	case nil:
		return nil, nil
	case string:
		if !json.Valid([]byte(schema)) {
			return nil, fmt.Errorf("schema is not valid JSON")
		}
		return json.RawMessage(schema), nil
	default:
		return json.Marshal(schema)
	}
}

type declarativeEntityTypeCollector struct {
	entityTypes []current.DeclarativeEntityType
}

func (c *declarativeEntityTypeCollector) Create(_ string, data interface{}) error {
	entry, ok := data.(*declarativeEntityTypeEntry)
	if !ok {
		return fmt.Errorf("unexpected declarative entity type %T", data)
	}
	c.entityTypes = append(c.entityTypes, entry.entityType)
	return nil
}

// declarativeEntityTypeAttributes returns the attributes a schema declares, by name. An entity type without a
// schema declares none.
func declarativeEntityTypeAttributes(schema json.RawMessage) (map[string]struct {
	Type string `json:"type"`
}, error) {
	if len(schema) == 0 {
		return nil, nil
	}
	var attributes map[string]struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(schema, &attributes); err != nil {
		return nil, err
	}
	return attributes, nil
}
