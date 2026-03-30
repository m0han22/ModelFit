package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

const envPrefix = "MODELPILOT"

// Viper / YAML / env keys (match defaults.json field names).
const (
	KeyOllamaHost  = "ollama_host"
	KeyReserveGB   = "reserve_gb"
	KeyDefaultTask = "default_task"

	KeyOllamaInsecureTLS = "ollama_insecure_tls"
)

// Load resolves the standard config directory, ensures it exists (0700 on create), loads Viper,
// and returns a Config with absolute paths.
func Load() (*Config, error) {
	dir, err := ConfigDir()
	if err != nil {
		return nil, err
	}
	return LoadFrom(dir)
}

// MustLoad is like Load but panics on error (e.g. unusable home directory).
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(fmt.Sprintf("modelpilot/internal/config: MustLoad: %v", err))
	}
	return cfg
}

// LoadFrom is like Load but uses dataDir as the only config file search path. The directory
// is created with 0700 when missing; paths in the returned Config are absolute.
func LoadFrom(dataDir string) (*Config, error) {
	abs, err := EnsureDataDir(dataDir)
	if err != nil {
		return nil, err
	}
	return loadViper(abs)
}

func loadViper(absDataDir string) (*Config, error) {
	v := viper.New()
	def := Default()
	v.SetDefault(KeyOllamaHost, def.OllamaHost)
	v.SetDefault(KeyReserveGB, def.ReserveGB)
	v.SetDefault(KeyDefaultTask, def.DefaultTask)

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(absDataDir)

	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, err
		}
	}

	cfg := Default()
	cfg.PathsUnder(absDataDir)
	cfg.OllamaHost = v.GetString(KeyOllamaHost)
	cfg.ReserveGB = v.GetFloat64(KeyReserveGB)
	cfg.DefaultTask = v.GetString(KeyDefaultTask)
	cfg.OllamaInsecureTLS = v.GetBool(KeyOllamaInsecureTLS)
	return &cfg, nil
}
