package config

import (
	_ "embed"
	"encoding/json"
)

//go:embed defaults.json
var defaultsJSON []byte

type defaultsFile struct {
	OllamaHost  string  `json:"ollama_host"`
	ReserveGB   float64 `json:"reserve_gb"`
	DefaultTask string  `json:"default_task"`
}

var embeddedScalars Config

func init() {
	var f defaultsFile
	if err := json.Unmarshal(defaultsJSON, &f); err != nil {
		panic("modelpilot/internal/config: invalid defaults.json: " + err.Error())
	}
	embeddedScalars = Config{
		OllamaHost:  f.OllamaHost,
		ReserveGB:   f.ReserveGB,
		DefaultTask: f.DefaultTask,
	}
}

// Default returns scalar defaults from the embedded defaults.json; DataDir and path fields are empty until PathsUnder or Load.
func Default() Config {
	c := embeddedScalars
	return c
}
