package tui

import "github.com/charmbracelet/bubbles/spinner"

func NewSpinner(theme Theme) spinner.Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = theme.Accent
	return s
}
