package catalog_test

import (
	"os"
	"path/filepath"
	"testing"

	"modelpilot/internal/catalog"
)

func TestLoadFiles_validFixtures(t *testing.T) {
	td := catalogRepoPath(t, "testdata")
	c, err := catalog.LoadFiles(filepath.Join(td, "models_valid.json"), filepath.Join(td, "quants_valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.GetModel("test-1b"); !ok {
		t.Fatal("expected test-1b")
	}
}

func TestLoadFiles_rejectsInvalidFixtures(t *testing.T) {
	td := catalogRepoPath(t, "testdata")
	t.Run("missing_tasks", func(t *testing.T) {
		_, err := catalog.LoadFiles(filepath.Join(td, "models_missing_tasks.json"), filepath.Join(td, "quants_valid.json"))
		if err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("bad_ollama_name", func(t *testing.T) {
		_, err := catalog.LoadFiles(filepath.Join(td, "models_bad_ollama.json"), filepath.Join(td, "quants_valid.json"))
		if err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("malformed_models_json", func(t *testing.T) {
		_, err := catalog.LoadFiles(filepath.Join(td, "models_malformed.json"), filepath.Join(td, "quants_valid.json"))
		if err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty_quants_tiers", func(t *testing.T) {
		_, err := catalog.LoadFiles(filepath.Join(td, "models_valid.json"), filepath.Join(td, "quants_empty_tiers.json"))
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestLoadFiles_rejectsOversizePayload(t *testing.T) {
	dir := t.TempDir()
	huge := make([]byte, catalog.MaxCatalogPayloadBytes)
	q := []byte(`{"schema_version":1,"tiers":[{"id":"Q","gib_per_param_b":1.0}]}`)
	modelsPath := filepath.Join(dir, "models.json")
	quantsPath := filepath.Join(dir, "quants.json")
	if err := os.WriteFile(modelsPath, huge, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(quantsPath, q, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.LoadFiles(modelsPath, quantsPath); err == nil {
		t.Fatal("expected oversize error")
	}
}
