package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func init() {
	// Force deterministic output across CI platforms.
	lipgloss.SetColorProfile(termenv.Ascii)
}

func TestTableRender_Plain(t *testing.T) {
	theme := DefaultTheme(termenv.Ascii, false)
	tbl := Table{
		Headers: []string{"Rank", "Model", "Score"},
		Rows: [][]string{
			{"1", "llama-3.2-3b", "0.675"},
			{"2", "phi3-mini", "0.635"},
		},
		Aligns: []Align{AlignRight, AlignLeft, AlignRight},
	}
	got := tbl.Render(theme)
	wantContains := []string{
		"Rank", "Model", "Score",
		"llama-3.2-3b", "phi3-mini",
		"0.675", "0.635",
	}
	for _, w := range wantContains {
		if !strings.Contains(got, w) {
			t.Errorf("table output missing %q\noutput:\n%s", w, got)
		}
	}
	// Right-align: scores should be padded on the left.
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected at least 3 lines, got %d: %q", len(lines), got)
	}
	for _, line := range lines {
		if strings.Contains(line, "0.635") && !strings.HasSuffix(strings.TrimRight(line, " "), "0.635") {
			t.Errorf("right-aligned score should be last non-space chars of line: %q", line)
		}
	}
}

func TestTableRender_EmptyHeaders(t *testing.T) {
	theme := DefaultTheme(termenv.Ascii, false)
	tbl := Table{}
	if got := tbl.Render(theme); got != "" {
		t.Errorf("empty table should render empty, got %q", got)
	}
}

func TestPadCell(t *testing.T) {
	cases := []struct {
		in    string
		width int
		align Align
		want  string
	}{
		{"abc", 6, AlignLeft, "abc   "},
		{"abc", 6, AlignRight, "   abc"},
		{"abc", 7, AlignCenter, "  abc  "},
		{"abcdef", 3, AlignLeft, "abcdef"}, // no truncation
	}
	for _, tc := range cases {
		if got := padCell(tc.in, tc.width, tc.align); got != tc.want {
			t.Errorf("padCell(%q, %d, %v) = %q, want %q", tc.in, tc.width, tc.align, got, tc.want)
		}
	}
}
