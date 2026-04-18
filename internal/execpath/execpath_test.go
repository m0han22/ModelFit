package execpath

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolve_preferred(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skip on windows")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "hello")
	if err := os.WriteFile(p, []byte("#!/bin/sh\necho\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Resolve("hello", []string{p})
	if err != nil {
		t.Fatal(err)
	}
	if got != p {
		t.Fatalf("got %q want %q", got, p)
	}
}

func TestResolveOllama_LookPath(t *testing.T) {
	// PATH may or may not have ollama; we only ensure no panic.
	_, err := ResolveOllama()
	if err != nil {
		// acceptable if ollama not installed in CI
		t.Log("ResolveOllama:", err)
	}
}
