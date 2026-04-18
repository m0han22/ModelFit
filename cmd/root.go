package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"modelpilot/internal/config"
)

// JSON, when true, requests machine-readable JSON output for all commands.
var JSON bool

// vramOverrideGiB is the persistent --vram-override value in GiB; -1 means unset (use detected VRAM).
var vramOverrideGiB float64

// ollamaInsecureTLS disables TLS verification for HTTPS Ollama (in addition to config/env).
var ollamaInsecureTLS bool

// AppCfg is set after a successful config.Load for commands that require it.
// It remains nil when load was skipped (e.g. version, help) or has not run yet.
var AppCfg *config.Config

var rootCmd = &cobra.Command{
	Use:   "modelfit",
	Short: "Find the best AI models for your hardware",
	Long: `ModelFit scans your system, checks your CPU, RAM, and GPU, 
and recommends local AI models with optimal quantization settings.
It also helps you install and run models with Ollama or other local runtimes.`,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&JSON, "json", false, "emit machine-readable JSON instead of tables")
	rootCmd.PersistentFlags().Float64Var(&vramOverrideGiB, "vram-override", -1,
		"override total usable GPU VRAM for fit/ranking (GiB); single machine-wide budget for MVP; omit or -1 to use detected values")
	rootCmd.PersistentFlags().BoolVar(&ollamaInsecureTLS, "insecure-ollama-tls", false,
		"disable TLS certificate verification for HTTPS Ollama API (insecure; use only with trusted hosts)")
	rootCmd.PersistentPreRunE = persistentPreRun
}

// OllamaInsecureTLSEffective is true when TLS verify should be skipped (flag, or config ollama_insecure_tls, or MODELPILOT_OLLAMA_INSECURE_TLS).
func OllamaInsecureTLSEffective() bool {
	if ollamaInsecureTLS {
		return true
	}
	if AppCfg != nil && AppCfg.OllamaInsecureTLS {
		return true
	}
	return false
}

// VRAMOverrideGiB returns a copy of the override when --vram-override is set (>= 0), else nil.
func VRAMOverrideGiB() *float64 {
	if vramOverrideGiB < 0 {
		return nil
	}
	v := vramOverrideGiB
	return &v
}

func persistentPreRun(cmd *cobra.Command, _ []string) error {
	if needsCatalogLoad(cmd) {
		if err := loadCatalog(); err != nil {
			return err
		}
	}
	if !needsConfig(cmd) {
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	AppCfg = cfg
	return nil
}

// needsConfig returns true for commands that need config.Load() (e.g. scan → AppCfg.HardwareCachePath).
func needsConfig(cmd *cobra.Command) bool {
	if cmd == rootCmd {
		return false
	}
	switch cmd.Name() {
	case "version", "help", "completion":
		return false
	case "bench", "upgrade", "compare", "run":
		return false
	default:
		return true
	}
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
