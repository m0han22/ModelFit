package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"modelpilot/internal/config"
	"modelpilot/internal/tui"
)

// JSON, when true, requests machine-readable JSON output for all commands.
var JSON bool

// vramOverrideGiB is the persistent --vram-override value in GiB; -1 means unset (use detected VRAM).
var vramOverrideGiB float64

// ollamaInsecureTLS disables TLS verification for HTTPS Ollama (in addition to config/env).
var ollamaInsecureTLS bool

// NoColor forces plain, ANSI-free output even on a TTY.
var NoColor bool

// NoTUI forces non-interactive pretty/plain output even on a TTY.
var NoTUI bool

// AppCfg is set after a successful config.Load for commands that require it.
var AppCfg *config.Config

var rootCmd = &cobra.Command{
	Use:   "modelfit",
	Short: "Find the best AI models for your hardware",
	Long: `ModelFit scans your system, checks your CPU, RAM, and GPU,
and recommends local AI models with optimal quantization settings.
It also helps you install and run models with Ollama or other local runtimes.`,
}

// defaultHelp captures Cobra's default help function so we can wrap it with a banner.
var defaultHelp func(*cobra.Command, []string)

func init() {
	rootCmd.PersistentFlags().BoolVar(&JSON, "json", false, "emit machine-readable JSON instead of tables")
	rootCmd.PersistentFlags().Float64Var(&vramOverrideGiB, "vram-override", -1,
		"override total usable GPU VRAM for fit/ranking (GiB); single machine-wide budget for MVP; omit or -1 to use detected values")
	rootCmd.PersistentFlags().BoolVar(&ollamaInsecureTLS, "insecure-ollama-tls", false,
		"disable TLS certificate verification for HTTPS Ollama API (insecure; use only with trusted hosts)")
	rootCmd.PersistentFlags().BoolVar(&NoColor, "no-color", false, "disable ANSI color output (also honors NO_COLOR / TERM=dumb)")
	rootCmd.PersistentFlags().BoolVar(&NoTUI, "no-tui", false, "disable interactive TUI; print styled static output instead")
	rootCmd.PersistentPreRunE = persistentPreRun

	defaultHelp = rootCmd.HelpFunc()
	rootCmd.SetHelpFunc(helpWithBanner)
}

// RenderMode resolves the active render mode from flags + environment.
func RenderMode() tui.RenderMode {
	return tui.Resolve(JSON, NoTUI, NoColor)
}

// Theme returns a lipgloss-backed theme derived from the resolved render mode.
func Theme() tui.Theme {
	return tui.ApplyGlobalStyle(RenderMode(), NoColor)
}

// OllamaInsecureTLSEffective is true when TLS verify should be skipped.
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

// helpWithBanner prepends the ModelFit wordmark + tagline before the default
// Cobra help body when output is a color-capable TTY. Scripted / piped /
// NO_COLOR / --json callers get the default Cobra help byte-for-byte.
func helpWithBanner(cmd *cobra.Command, args []string) {
	out := cmd.OutOrStdout()
	if tui.StdoutIsTTY() && tui.ColorEnabled(NoColor) && !JSON {
		theme := tui.ApplyGlobalStyle(tui.ModePretty, NoColor)
		fmt.Fprintln(out, tui.Banner(theme))
		fmt.Fprintln(out, theme.Subtitle.Render("Right-size local LLMs for your hardware."))
		fmt.Fprintln(out)
	}
	if defaultHelp != nil {
		defaultHelp(cmd, args)
	}
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

