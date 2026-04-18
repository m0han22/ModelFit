package catalog_test

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"modelpilot/internal/catalog"
)

func TestOpenDefault_GetModel(t *testing.T) {
	c, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	m, ok := c.GetModel("llama-3.2-3b")
	if !ok {
		t.Fatal("expected llama-3.2-3b")
	}
	if m.OllamaName != "llama3.2:3b" {
		t.Fatalf("ollama_name = %q", m.OllamaName)
	}
	_, ok = c.GetModel("nope")
	if ok {
		t.Fatal("expected miss")
	}
}

func TestCatalog_ListModels(t *testing.T) {
	c, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	list := c.ListModels()
	if len(list) != len(c.Models.Models) {
		t.Fatalf("len %d vs %d", len(list), len(c.Models.Models))
	}
}

func TestCatalog_ModelsByTask(t *testing.T) {
	c, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	chat := c.ModelsByTask("chat")
	if len(chat) < 1 {
		t.Fatal("expected chat models")
	}
	for _, m := range chat {
		var found bool
		for _, tk := range m.Tasks {
			if tk == "chat" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("model %q missing chat in tasks", m.ID)
		}
	}
	if len(c.ModelsByTask("")) != 0 {
		t.Fatal("empty task should yield none")
	}
}

func TestLoadFS_embeddedPaths(t *testing.T) {
	data := catalogRepoPath(t, "data")
	mb, err := os.ReadFile(filepath.Join(data, "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	qb, err := os.ReadFile(filepath.Join(data, "quants.json"))
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{
		"data/models.json": &fstest.MapFile{Data: mb},
		"data/quants.json": &fstest.MapFile{Data: qb},
	}
	c, err := catalog.LoadFS(fsys, "data")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.GetModel("phi3-mini"); !ok {
		t.Fatal("expected phi3-mini")
	}
}

func TestLoad_dir(t *testing.T) {
	dir := t.TempDir()
	data := catalogRepoPath(t, "data")
	mb, err := os.ReadFile(filepath.Join(data, "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	qb, err := os.ReadFile(filepath.Join(data, "quants.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "models.json"), mb, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "quants.json"), qb, 0600); err != nil {
		t.Fatal(err)
	}

	c, err := catalog.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.ListModels()) < 1 {
		t.Fatal("expected models")
	}
}

func TestLoadFiles_explicitPaths(t *testing.T) {
	dir := t.TempDir()
	data := catalogRepoPath(t, "data")
	mb, err := os.ReadFile(filepath.Join(data, "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	qb, err := os.ReadFile(filepath.Join(data, "quants.json"))
	if err != nil {
		t.Fatal(err)
	}
	mp := filepath.Join(dir, "models.json")
	qp := filepath.Join(dir, "quants.json")
	if err := os.WriteFile(mp, mb, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(qp, qb, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := catalog.LoadFiles(mp, qp)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.GetModel("mistral-7b"); !ok {
		t.Fatal("expected mistral-7b")
	}
}

func TestLoadFiles_relativePaths(t *testing.T) {
	dir := t.TempDir()
	data := catalogRepoPath(t, "data")
	mb, err := os.ReadFile(filepath.Join(data, "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	qb, err := os.ReadFile(filepath.Join(data, "quants.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "models.json"), mb, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "quants.json"), qb, 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	c, err := catalog.LoadFiles("models.json", "quants.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.ListModels()) < 1 {
		t.Fatal("expected models")
	}
}

func TestLoad_duplicateModelID(t *testing.T) {
	data := catalogRepoPath(t, "data")
	qb, err := os.ReadFile(filepath.Join(data, "quants.json"))
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{
		"models.json": &fstest.MapFile{Data: []byte(`{
			"schema_version": 1,
			"models": [
				{"id": "a", "family": "x", "tasks": [], "params_b": 1, "context_window": 1, "ollama_name": "a:1"},
				{"id": "a", "family": "x", "tasks": [], "params_b": 1, "context_window": 1, "ollama_name": "a:2"}
			]
		}`)},
		"quants.json": &fstest.MapFile{Data: qb},
	}
	_, err = catalog.LoadFS(fsys, ".")
	if err == nil {
		t.Fatal("expected duplicate id error")
	}
}
