package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
)

const bannerASCII = `
███╗   ███╗ ██████╗ ██████╗ ███████╗██╗     ███████╗██╗████████╗
████╗ ████║██╔═══██╗██╔══██╗██╔════╝██║     ██╔════╝██║╚══██╔══╝
██╔████╔██║██║   ██║██║  ██║█████╗  ██║     █████╗  ██║   ██║
██║╚██╔╝██║██║   ██║██║  ██║██╔══╝  ██║     ██╔══╝  ██║   ██║
██║ ╚═╝ ██║╚██████╔╝██████╔╝███████╗███████╗██║     ██║   ██║
╚═╝     ╚═╝ ╚═════╝ ╚═════╝ ╚══════╝╚══════╝╚═╝     ╚═╝   ╚═╝`

const bannerPlain = `
 __  __  ___  ___  ___ _    ___ ___ _____
|  \/  |/ _ \|   \| __| |  | __|_ _|_   _|
| |\/| | (_) | |) | _|| |__| _| | |  | |
|_|  |_|\___/|___/|___|____|_| |___| |_|`

const tagline = "Right-size local LLMs for your hardware."

func Banner(theme Theme) string {
	if !theme.Color {
		return strings.TrimLeft(bannerPlain, "\n")
	}
	return gradient(strings.TrimLeft(bannerASCII, "\n"), theme.GradientStart, theme.GradientEnd)
}

func BannerCompact(theme Theme) string {
	title := "MODELFIT"
	if !theme.Color {
		return title
	}
	return gradient(title, theme.GradientStart, theme.GradientEnd)
}

func Splash(theme Theme, version, commit string) string {
	var b strings.Builder
	b.WriteString(Banner(theme))
	b.WriteString("\n\n")
	if theme.Color {
		b.WriteString(theme.Subtitle.Render(tagline))
	} else {
		b.WriteString(tagline)
	}
	b.WriteString("\n")
	verLine := fmt.Sprintf("version %s", version)
	if commit != "" {
		verLine += fmt.Sprintf(" · commit %s", commit)
	}
	if theme.Color {
		b.WriteString(theme.Muted.Render(verLine))
	} else {
		b.WriteString(verLine)
	}
	b.WriteString("\n")
	hint := "find · search · scan · install · ? help"
	if theme.Color {
		b.WriteString(theme.Footer.Render(hint))
	} else {
		b.WriteString(hint)
	}
	b.WriteString("\n")
	return b.String()
}

func gradient(s string, start, end lipgloss.Color) string {
	c1, err1 := colorful.Hex(string(start))
	c2, err2 := colorful.Hex(string(end))
	if err1 != nil || err2 != nil {
		return s
	}
	lines := strings.Split(s, "\n")
	var out strings.Builder
	for li, line := range lines {
		runes := []rune(line)
		for i, r := range runes {
			if r == ' ' {
				out.WriteRune(r)
				continue
			}
			var t float64
			if len(runes) > 1 {
				t = float64(i) / float64(len(runes)-1)
			}
			mixed := c1.BlendLab(c2, t).Clamped()
			hex := mixed.Hex()
			styled := lipgloss.NewStyle().
				Foreground(lipgloss.Color(hex)).
				Bold(true).
				Render(string(r))
			out.WriteString(styled)
		}
		if li < len(lines)-1 {
			out.WriteByte('\n')
		}
	}
	return out.String()
}
