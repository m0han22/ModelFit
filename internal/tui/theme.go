package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type Theme struct {
	Profile termenv.Profile
	Color   bool

	Title      lipgloss.Style
	Subtitle   lipgloss.Style
	Header     lipgloss.Style
	Row        lipgloss.Style
	RowAlt     lipgloss.Style
	Muted      lipgloss.Style
	Accent     lipgloss.Style
	Good       lipgloss.Style
	Warn       lipgloss.Style
	Bad        lipgloss.Style
	Border     lipgloss.Style
	Footer     lipgloss.Style
	KeyBinding lipgloss.Style
	KeyDesc    lipgloss.Style

	GradientStart lipgloss.Color
	GradientEnd   lipgloss.Color
}

func DefaultTheme(profile termenv.Profile, color bool) Theme {
	if !color {
		profile = termenv.Ascii
	}

	accent := lipgloss.Color("#7AA2F7")
	violet := lipgloss.Color("#BB9AF7")
	cyan := lipgloss.Color("#7DCFFF")
	good := lipgloss.Color("#9ECE6A")
	warn := lipgloss.Color("#E0AF68")
	bad := lipgloss.Color("#F7768E")
	muted := lipgloss.Color("#565F89")
	fg := lipgloss.Color("#C0CAF5")

	t := Theme{Profile: profile, Color: color}

	t.Title = lipgloss.NewStyle().Bold(true).Foreground(accent)
	t.Subtitle = lipgloss.NewStyle().Foreground(violet)
	t.Header = lipgloss.NewStyle().Bold(true).Foreground(cyan).Underline(true)
	t.Row = lipgloss.NewStyle().Foreground(fg)
	t.RowAlt = lipgloss.NewStyle().Foreground(fg).Faint(true)
	t.Muted = lipgloss.NewStyle().Foreground(muted)
	t.Accent = lipgloss.NewStyle().Foreground(accent).Bold(true)
	t.Good = lipgloss.NewStyle().Foreground(good).Bold(true)
	t.Warn = lipgloss.NewStyle().Foreground(warn).Bold(true)
	t.Bad = lipgloss.NewStyle().Foreground(bad).Bold(true)
	t.Border = lipgloss.NewStyle().Foreground(muted)
	t.Footer = lipgloss.NewStyle().Foreground(muted).Italic(true)
	t.KeyBinding = lipgloss.NewStyle().Foreground(accent).Bold(true)
	t.KeyDesc = lipgloss.NewStyle().Foreground(muted)

	t.GradientStart = cyan
	t.GradientEnd = violet

	return t
}
