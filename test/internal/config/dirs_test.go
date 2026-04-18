package config_test

import (
	"path/filepath"
	"testing"

	"modelpilot/internal/config"
)

func TestConfigDir_XDG(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("HOME", "/unused-for-this-test")

	got, err := config.ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "modelpilot")
	if got != want {
		t.Fatalf("ConfigDir() = %q, want %q", got, want)
	}
}

func TestConfigDir_XDG_tildeExpansion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "~/xdg")

	got, err := config.ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "xdg", "modelpilot")
	if got != want {
		t.Fatalf("ConfigDir() = %q, want %q", got, want)
	}
}
