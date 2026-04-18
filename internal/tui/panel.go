package tui

import "github.com/charmbracelet/lipgloss"

func Panel(theme Theme, title, body string) string {
	if !theme.Color {
		var out string
		if title != "" {
			out = title + "\n"
		}
		return out + indent(body, "  ")
	}
	inner := body
	if title != "" {
		inner = theme.Accent.Render(title) + "\n" + body
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.GradientStart).
		Padding(0, 1).
		Render(inner)
}

func indent(s, prefix string) string {
	if s == "" {
		return s
	}
	out := ""
	for _, line := range splitLines(s) {
		out += prefix + line + "\n"
	}
	return out
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}
