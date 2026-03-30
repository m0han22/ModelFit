package ollama_test

import (
	"strings"
	"testing"

	"modelpilot/internal/ollama"
)

func TestWarnIfInsecureHTTP(t *testing.T) {
	var b strings.Builder
	ollama.WarnIfInsecureHTTP(&b, "http://192.168.1.10:11434")
	if b.Len() == 0 {
		t.Fatal("expected warning")
	}
	b.Reset()
	ollama.WarnIfInsecureHTTP(&b, "http://127.0.0.1:11434")
	if b.Len() != 0 {
		t.Fatalf("unexpected localhost warning: %q", b.String())
	}
}

func TestIsTagInstalled(t *testing.T) {
	tags := []string{"llama3.2:3b", "phi3:latest", "foo:bar"}
	if !ollama.IsTagInstalled(tags, "llama3.2:3b") {
		t.Fatal()
	}
	if !ollama.IsTagInstalled(tags, "phi3") {
		t.Fatal()
	}
	if ollama.IsTagInstalled(tags, "missing") {
		t.Fatal()
	}
}
