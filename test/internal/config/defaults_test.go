package config_test

import (
	"testing"

	"modelpilot/internal/config"
)

func TestDefault_embeddedScalars(t *testing.T) {
	d := config.Default()
	if d.OllamaHost != "http://127.0.0.1:11434" {
		t.Errorf("OllamaHost = %q", d.OllamaHost)
	}
	if d.ReserveGB != 2.0 {
		t.Errorf("ReserveGB = %v", d.ReserveGB)
	}
	if d.DefaultTask != "" {
		t.Errorf("DefaultTask = %q", d.DefaultTask)
	}
	if d.DataDir != "" || d.ConfigFilePath != "" || d.HardwareCachePath != "" {
		t.Errorf("path fields should be empty, got %+v", d)
	}
}
