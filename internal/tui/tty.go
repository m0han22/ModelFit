package tui

import (
	"os"
	"strings"

	"github.com/muesli/termenv"
	"golang.org/x/term"
)

func StdoutIsTTY() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

func Width() int {
	if !StdoutIsTTY() {
		return 100
	}
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 100
	}
	return w
}

func Height() int {
	if !StdoutIsTTY() {
		return 40
	}
	_, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || h <= 0 {
		return 40
	}
	return h
}

func ColorEnabled(noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if v := os.Getenv("CLICOLOR"); v == "0" {
		return false
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	return true
}

func DetectProfile() termenv.Profile {
	return termenv.EnvColorProfile()
}
