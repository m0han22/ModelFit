package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"modelpilot/internal/tui"
)

// Version is set at link time, e.g. -ldflags "-X modelpilot/cmd.Version=0.1.0".
var Version = "dev"

// Commit is set at link time, e.g. git short SHA, or remains "unknown".
var Commit = "unknown"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	RunE:  runVersion,
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

func runVersion(cmd *cobra.Command, _ []string) error {
	out := cmd.OutOrStdout()
	if JSON {
		payload := struct {
			Version string `json:"version"`
			Commit  string `json:"commit"`
		}{Version: Version, Commit: Commit}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(payload)
	}
	mode := RenderMode()
	if mode == tui.ModePlain {
		fmt.Fprintf(out, "%s %s\n", rootCmd.Name(), Version)
		fmt.Fprintf(out, "commit %s\n", Commit)
		return nil
	}
	theme := tui.ApplyGlobalStyle(mode, NoColor)
	_, _ = io.WriteString(out, tui.Splash(theme, Version, Commit))
	return nil
}
