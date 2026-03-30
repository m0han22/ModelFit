package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ErrEmptyPath is returned when a directory argument is empty or whitespace-only.
var ErrEmptyPath = errors.New("empty path")

// EnsureDataDir returns an absolute, cleaned path and creates the directory (and parents)
// with mode 0700 when any parent is missing. If the directory already exists, permissions are left unchanged.
func EnsureDataDir(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", ErrEmptyPath
	}
	abs, err := filepath.Abs(filepath.Clean(dir))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return "", err
	}
	return abs, nil
}

// ConfigDir returns the application data directory used for config and cache files.
//
// Resolution:
//   - If XDG_CONFIG_HOME is set and non-empty (after trim), returns filepath.Join(expanded, "modelpilot").
//   - Otherwise returns filepath.Join(os.UserHomeDir(), ".modelpilot").
//
// XDG_CONFIG_HOME may use a leading "~" or "~/", which are expanded with the current user's home.
// The result is suitable as Config.DataDir: config.yaml and hardware.json live in this single tree.
func ConfigDir() (string, error) {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		expanded, err := expandHome(xdg)
		if err != nil {
			return "", err
		}
		return filepath.Join(expanded, "modelpilot"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".modelpilot"), nil
}

func expandHome(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "~" || p == "~/" {
		return os.UserHomeDir()
	}
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, p[2:]), nil
	}
	return filepath.Clean(p), nil
}
