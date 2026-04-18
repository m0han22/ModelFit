package catalog_test

import (
	"path/filepath"
	"testing"
)

// catalogRepoPath returns paths under internal/catalog (data/, testdata/) when tests run with cwd = test/internal/catalog.
func catalogRepoPath(t *testing.T, elem ...string) string {
	t.Helper()
	base := filepath.Join("..", "..", "..", "internal", "catalog")
	return filepath.Join(append([]string{base}, elem...)...)
}
