package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"modelpilot/internal/config"
)

func TestLoadFrom_missingFile_usesEmbeddedDefaults(t *testing.T) {
	dir := t.TempDir()
	wantAbs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadFrom(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OllamaHost != "http://127.0.0.1:11434" {
		t.Fatalf("OllamaHost = %q", cfg.OllamaHost)
	}
	if cfg.ReserveGB != 2.0 {
		t.Fatalf("ReserveGB = %v", cfg.ReserveGB)
	}
	if cfg.DataDir != wantAbs {
		t.Fatalf("DataDir = %q, want %q", cfg.DataDir, wantAbs)
	}
}

func TestLoadFrom_yamlOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("ollama_host: http://example:11434\nreserve_gb: 1.5\ndefault_task: chat\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadFrom(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OllamaHost != "http://example:11434" {
		t.Fatalf("OllamaHost = %q", cfg.OllamaHost)
	}
	if cfg.ReserveGB != 1.5 {
		t.Fatalf("ReserveGB = %v", cfg.ReserveGB)
	}
	if cfg.DefaultTask != "chat" {
		t.Fatalf("DefaultTask = %q", cfg.DefaultTask)
	}
}

func TestLoadFrom_envOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MODELPILOT_RESERVE_GB", "4")
	t.Setenv("MODELPILOT_OLLAMA_HOST", "http://env:11434")

	cfg, err := config.LoadFrom(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OllamaHost != "http://env:11434" {
		t.Fatalf("OllamaHost = %q", cfg.OllamaHost)
	}
	if cfg.ReserveGB != 4 {
		t.Fatalf("ReserveGB = %v", cfg.ReserveGB)
	}
}

// Precedence: embedded defaults < config.yaml < environment (Viper AutomaticEnv wins on Get*).
func TestLoadFrom_precedence_envOverridesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("ollama_host: http://from-file:11434\nreserve_gb: 1.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MODELPILOT_OLLAMA_HOST", "http://from-env:11434")

	cfg, err := config.LoadFrom(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OllamaHost != "http://from-env:11434" {
		t.Fatalf("OllamaHost = %q, want env to override file", cfg.OllamaHost)
	}
	if cfg.ReserveGB != 1.0 {
		t.Fatalf("ReserveGB = %v, want value from file when env unset", cfg.ReserveGB)
	}
}
