package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type RenderMode int

const (
	ModePlain RenderMode = iota
	ModePretty
	ModeTUI
)

func (m RenderMode) String() string {
	switch m {
	case ModeTUI:
		return "tui"
	case ModePretty:
		return "pretty"
	default:
		return "plain"
	}
}

func Resolve(jsonFlag, noTUI, noColor bool) RenderMode {
	if jsonFlag {
		return ModePlain
	}
	if !ColorEnabled(noColor) {
		if !StdoutIsTTY() || noTUI {
			return ModePlain
		}
		return ModePlain
	}
	if !StdoutIsTTY() || noTUI {
		return ModePretty
	}
	return ModeTUI
}

func ApplyGlobalStyle(mode RenderMode, noColor bool) Theme {
	color := ColorEnabled(noColor) && mode != ModePlain
	var profile termenv.Profile
	if color {
		profile = DetectProfile()
	} else {
		profile = termenv.Ascii
	}
	lipgloss.SetColorProfile(profile)
	return DefaultTheme(profile, color)
}
