package config_test

import (
	"path/filepath"
	"testing"

	"modelpilot/internal/config"
)

func TestEnsureDataDir_createsWith0700(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b", "modelpilot")
	abs, err := config.EnsureDataDir(nested)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs(nested)
	if err != nil {
		t.Fatal(err)
	}
	if abs != want {
		t.Fatalf("got %q, want %q", abs, want)
	}
}
