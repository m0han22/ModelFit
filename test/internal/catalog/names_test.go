package catalog_test

import (
	"testing"

	"modelpilot/internal/catalog"
)

func TestValidOllamaName(t *testing.T) {
	ok := []string{"llama3.2:3b", "phi3:mini", "Q4_K_M", "a-b", "a_b", "x"}
	bad := []string{"", "has space", "bad;cmd", "new\nline", "foo/bar"}
	for _, s := range ok {
		if !catalog.ValidOllamaName(s) {
			t.Fatalf("want ok: %q", s)
		}
	}
	for _, s := range bad {
		if catalog.ValidOllamaName(s) {
			t.Fatalf("want reject: %q", s)
		}
	}
}
