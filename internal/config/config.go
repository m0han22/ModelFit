package config

import "path/filepath"

const (
	// ConfigFileName is the optional Viper config file under DataDir.
	ConfigFileName = "config.yaml"

	// HardwareCacheFile is the cached hardware scan JSON under DataDir.
	HardwareCacheFile = "hardware.json"

	// BenchOverridesFile is optional per-model score overrides (see internal/benchoverrides).
	BenchOverridesFile = "bench_overrides.json"
)

// Config holds user preferences and resolved absolute paths under DataDir.
type Config struct {
	// OllamaHost is the Ollama API base URL (scheme + host + port, no trailing path).
	OllamaHost string

	// ReserveGB is VRAM headroom in GiB when estimating whether a model fits.
	ReserveGB float64

	// DefaultTask is the default --task for find (e.g. chat, code); empty means none.
	DefaultTask string

	// OllamaInsecureTLS disables TLS verification for HTTPS Ollama API calls (use only on trusted networks).
	OllamaInsecureTLS bool

	// DataDir is the application directory, typically ~/.modelpilot or XDG-based.
	DataDir string

	// ConfigFilePath is the optional YAML file: filepath.Join(DataDir, ConfigFileName).
	ConfigFilePath string

	// HardwareCachePath is the hardware JSON cache: filepath.Join(DataDir, HardwareCacheFile).
	HardwareCachePath string
}

// PathsUnder sets DataDir, ConfigFilePath, and HardwareCachePath from dataDir (should be absolute).
func (c *Config) PathsUnder(dataDir string) {
	c.DataDir = dataDir
	c.ConfigFilePath = filepath.Join(dataDir, ConfigFileName)
	c.HardwareCachePath = filepath.Join(dataDir, HardwareCacheFile)
}

// BenchOverridesPath is the optional bench-overrides JSON beside config.yaml.
func (c *Config) BenchOverridesPath() string {
	return filepath.Join(c.DataDir, BenchOverridesFile)
}
