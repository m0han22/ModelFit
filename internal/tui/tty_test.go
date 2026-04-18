package tui

import (
	"os"
	"testing"
)

func TestColorEnabled(t *testing.T) {
	// Snapshot env we mutate.
	orig := map[string]string{
		"NO_COLOR": os.Getenv("NO_COLOR"),
		"CLICOLOR": os.Getenv("CLICOLOR"),
		"TERM":     os.Getenv("TERM"),
	}
	t.Cleanup(func() {
		for k, v := range orig {
			if v == "" {
				_ = os.Unsetenv(k)
			} else {
				_ = os.Setenv(k, v)
			}
		}
	})

	tests := []struct {
		name     string
		env      map[string]string
		noColor  bool
		expected bool
	}{
		{"default", map[string]string{"NO_COLOR": "", "CLICOLOR": "", "TERM": "xterm-256color"}, false, true},
		{"flag", map[string]string{"NO_COLOR": "", "CLICOLOR": "", "TERM": "xterm-256color"}, true, false},
		{"NO_COLOR set", map[string]string{"NO_COLOR": "1", "CLICOLOR": "", "TERM": "xterm-256color"}, false, false},
		{"CLICOLOR=0", map[string]string{"NO_COLOR": "", "CLICOLOR": "0", "TERM": "xterm-256color"}, false, false},
		{"TERM=dumb", map[string]string{"NO_COLOR": "", "CLICOLOR": "", "TERM": "dumb"}, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				if v == "" {
					_ = os.Unsetenv(k)
				} else {
					_ = os.Setenv(k, v)
				}
			}
			got := ColorEnabled(tc.noColor)
			if got != tc.expected {
				t.Fatalf("ColorEnabled(%v) env=%v -> got %v want %v", tc.noColor, tc.env, got, tc.expected)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	// --json always forces ModePlain regardless of other flags.
	if got := Resolve(true, false, false); got != ModePlain {
		t.Fatalf("Resolve json=true -> %v want %v", got, ModePlain)
	}
	if got := Resolve(true, true, true); got != ModePlain {
		t.Fatalf("Resolve json=true all -> %v want %v", got, ModePlain)
	}
}
