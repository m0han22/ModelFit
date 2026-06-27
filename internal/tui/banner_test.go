package tui

import (
	"strings"
	"testing"

	"github.com/muesli/termenv"
)

func TestBannerPlainHasNoANSI(t *testing.T) {
	theme := DefaultTheme(termenv.Ascii, false)
	got := Banner(theme)
	if strings.Contains(got, "\x1b[") {
		t.Errorf("plain banner should not contain ANSI escapes:\n%s", got)
	}
	// Contains the ASCII wordmark.
	if !strings.Contains(got, "MODELFIT") && !strings.Contains(got, "|  \\/  |") {
		t.Errorf("plain banner missing wordmark fallback: %q", got)
	}
}

func TestBannerCompactPlain(t *testing.T) {
	theme := DefaultTheme(termenv.Ascii, false)
	got := BannerCompact(theme)
	if got != "MODELFIT" {
		t.Errorf("BannerCompact plain got %q, want %q", got, "MODELFIT")
	}
}

func TestSplashPlain(t *testing.T) {
	theme := DefaultTheme(termenv.Ascii, false)
	got := Splash(theme, "1.2.3", "abcd123")
	if !strings.Contains(got, "1.2.3") {
		t.Errorf("splash missing version: %s", got)
	}
	if !strings.Contains(got, "abcd123") {
		t.Errorf("splash missing commit: %s", got)
	}
	if !strings.Contains(got, "Right-size local LLMs") {
		t.Errorf("splash missing tagline: %s", got)
	}
	if strings.Contains(got, "\x1b[") {
		t.Errorf("plain splash should not contain ANSI escapes:\n%s", got)
	}
}
