// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package migration_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	modulePath    = "github.com/thunder-id/thunderid/"
	migrationPath = modulePath + "internal/system/migration"
	declarativePk = migrationPath + "/declarative"
)

// infrastructureImports are the only packages outside the migration tree that the engine, the operations, the
// releases and the current selector may import. They are generic database and utility packages, never business
// packages such as entity types, connections or organization units.
var infrastructureImports = map[string]bool{
	modulePath + "internal/system/database/model":    true,
	modulePath + "internal/system/database/provider": true,
	modulePath + "internal/system/utils":             true,
	modulePath + "pkg/thunderidengine/providers":     true,
}

// TestMigrationCoreImportsNoBusinessPackages keeps the engine, the operations, the releases and the current
// selector independent of the server. Anything that needs server knowledge reaches them through the declarative
// package or cmd/server, which hand it over as a narrow interface in the release dependencies.
func TestMigrationCoreImportsNoBusinessPackages(t *testing.T) {
	for _, dir := range []string{"engine", "operations", "releases", "current"} {
		for _, file := range goFiles(t, dir) {
			for _, path := range imports(t, file) {
				if !strings.HasPrefix(path, modulePath) || infrastructureImports[path] {
					continue
				}
				if path == migrationPath || strings.HasPrefix(path, migrationPath+"/") {
					require.NotEqual(t, declarativePk, path, "%s must not import the declarative package", file)
					continue
				}
				require.Failf(t, "business package imported", "%s imports %s", file, path)
			}
		}
	}
}

// TestNoServerPackageImportsMigration keeps the dependency pointing one way: the server composes the migration
// system in cmd/server, and no package of the server depends on it.
func TestNoServerPackageImportsMigration(t *testing.T) {
	internalDir := filepath.Join("..", "..")
	for _, file := range goFiles(t, internalDir) {
		if strings.HasPrefix(filepath.ToSlash(file), "../../system/migration/") {
			continue
		}
		for _, path := range imports(t, file) {
			require.Falsef(t, path == migrationPath || strings.HasPrefix(path, migrationPath+"/"),
				"%s imports %s", file, path)
		}
	}
}

func goFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}
		return nil
	})
	require.NoError(t, err)
	require.NotEmpty(t, files, "no Go files found under %s", root)
	return files
}

func imports(t *testing.T, file string) []string {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	require.NoError(t, err)
	paths := make([]string, 0, len(parsed.Imports))
	for _, spec := range parsed.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		require.NoError(t, err)
		paths = append(paths, path)
	}
	return paths
}
