package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Align int

const (
	AlignLeft Align = iota
	AlignRight
	AlignCenter
)

type Table struct {
	Headers []string
	Rows    [][]string
	Aligns  []Align
	Widths  []int
}

func (t Table) Render(theme Theme) string {
	if len(t.Headers) == 0 {
		return ""
	}
	widths := t.computeWidths()
	var b strings.Builder

	header := make([]string, len(t.Headers))
	for i, h := range t.Headers {
		header[i] = theme.Header.Render(padCell(h, widths[i], t.alignOf(i)))
	}
	b.WriteString(strings.Join(header, "  "))
	b.WriteString("\n")

	if theme.Color {
		sepChars := make([]string, len(t.Headers))
		for i := range t.Headers {
			sepChars[i] = strings.Repeat("─", widths[i])
		}
		b.WriteString(theme.Border.Render(strings.Join(sepChars, "  ")))
		b.WriteString("\n")
	}

	for ri, row := range t.Rows {
		cells := make([]string, len(t.Headers))
		for i := range t.Headers {
			var raw string
			if i < len(row) {
				raw = row[i]
			}
			cells[i] = padCell(raw, widths[i], t.alignOf(i))
		}
		line := strings.Join(cells, "  ")
		if theme.Color && ri%2 == 1 {
			line = theme.RowAlt.Render(line)
		} else if theme.Color {
			line = theme.Row.Render(line)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func (t Table) alignOf(i int) Align {
	if i < len(t.Aligns) {
		return t.Aligns[i]
	}
	return AlignLeft
}

func (t Table) computeWidths() []int {
	widths := make([]int, len(t.Headers))
	for i, h := range t.Headers {
		widths[i] = lipgloss.Width(h)
	}
	for _, row := range t.Rows {
		for i := range t.Headers {
			if i < len(row) {
				w := lipgloss.Width(row[i])
				if w > widths[i] {
					widths[i] = w
				}
			}
		}
	}
	for i := range widths {
		if i < len(t.Widths) && t.Widths[i] > 0 && t.Widths[i] > widths[i] {
			widths[i] = t.Widths[i]
		}
	}
	return widths
}

func padCell(s string, width int, a Align) string {
	visible := lipgloss.Width(s)
	pad := width - visible
	if pad <= 0 {
		return s
	}
	switch a {
	case AlignRight:
		return strings.Repeat(" ", pad) + s
	case AlignCenter:
		l := pad / 2
		r := pad - l
		return strings.Repeat(" ", l) + s + strings.Repeat(" ", r)
	default:
		return s + strings.Repeat(" ", pad)
	}
}
