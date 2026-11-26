// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"
	"fmt"
	"strings"

	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

type entityTypeReferenceDirection string

const (
	entityTypeReferenceForward  entityTypeReferenceDirection = "forward"
	entityTypeReferenceRollback entityTypeReferenceDirection = "rollback"
)

type entityTypeReferenceMapping struct {
	byName   map[string]string
	byHandle map[string]string
	// declaredByName and declaredByHandle hold the read-only entity types from declarative resource
	// files, keyed by category and value only. They are not scoped to a deployment.
	declaredByName   map[string]string
	declaredByHandle map[string]string
}

type ambiguousEntityTypeReferenceError struct {
	value string
}

func (e *ambiguousEntityTypeReferenceError) Error() string {
	return fmt.Sprintf("entity-type reference %q is both a legacy name and a different handle", e.value)
}

func (m entityTypeReferenceMapping) validateUnambiguous() error {
	for key, handle := range m.byName {
		if name, exists := m.byHandle[key]; exists && (handle != name || referenceValue(key) != handle) {
			return &ambiguousEntityTypeReferenceError{value: referenceValue(key)}
		}
	}
	for key, handle := range m.declaredByName {
		if name, exists := m.declaredByHandle[key]; exists && (handle != name || referenceValue(key) != handle) {
			return &ambiguousEntityTypeReferenceError{value: referenceValue(key)}
		}
	}
	return nil
}

func referenceValue(key string) string {
	index := strings.LastIndexByte(key, '\x00')
	if index < 0 {
		return key
	}
	return key[index+1:]
}

func (m *entityTypeReferenceMapping) addDeclared(declared []DeclarativeEntityType) {
	if len(declared) == 0 {
		return
	}
	m.declaredByName = make(map[string]string, len(declared))
	m.declaredByHandle = make(map[string]string, len(declared))
	for _, entityType := range declared {
		prefix := entityType.Category + "\x00"
		m.declaredByName[prefix+entityType.DisplayName] = entityType.Handle
		m.declaredByHandle[prefix+entityType.Handle] = entityType.DisplayName
	}
}

func readEntityTypeReferenceMapping(
	ctx context.Context,
	access engine.ReadAccess,
	deploymentID string,
) (entityTypeReferenceMapping, bool, error) {
	records, err := readEntityTypeHandleRecords(ctx, access, deploymentID)
	if err != nil {
		return entityTypeReferenceMapping{}, false, err
	}
	mapping := entityTypeReferenceMapping{
		byName:   make(map[string]string, len(records)),
		byHandle: make(map[string]string, len(records)),
	}
	complete := true
	for _, record := range records {
		if record.handle == "" {
			complete = false
			continue
		}
		keyPrefix := record.deploymentID + "\x00" + record.category + "\x00"
		mapping.byName[keyPrefix+record.name] = record.handle
		mapping.byHandle[keyPrefix+record.handle] = record.name
	}
	return mapping, complete, nil
}

func readEntityTypeReferencePayload(row engine.QueryRow, column string, optional bool) (string, error) {
	value, exists := row[column]
	if !exists || value == nil {
		if optional {
			return "", nil
		}
		return "", fmt.Errorf("column %q is missing", column)
	}
	switch typed := value.(type) {
	case string:
		return typed, nil
	case []byte:
		return string(typed), nil
	default:
		return "", fmt.Errorf("column %q has unsupported type %T", column, value)
	}
}
