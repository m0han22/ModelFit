package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"

	"modelpilot/internal/catalog"
	"modelpilot/internal/execpath"
	"modelpilot/internal/tui"
)

var installCmd = &cobra.Command{
	Use:   "install MODEL_ID",
	Short: "Pull a catalog model using Ollama (ollama pull <ollama_name>)",
	Args:  cobra.ExactArgs(1),
	RunE:  runInstall,
}

func init() {
	rootCmd.AddCommand(installCmd)
}

func runInstall(cmd *cobra.Command, args []string) error {
	if AppCatalog == nil {
		return fmt.Errorf("catalog not loaded")
	}
	id := args[0]
	m, ok := AppCatalog.GetModel(id)
	if !ok {
		return fmt.Errorf("unknown catalog model id %q", id)
	}
	name := m.OllamaName
	if !catalog.ValidOllamaName(name) {
		return fmt.Errorf("catalog model %q has invalid ollama_name %q", id, name)
	}
	ollamaBin, err := execpath.ResolveOllama()
	if err != nil {
		return fmt.Errorf("ollama CLI not found: %w", err)
	}
	if RenderMode() == tui.ModeTUI {
		return tui.RunInstall(ollamaBin, name)
	}
	c := exec.Command(ollamaBin, "pull", name)
	c.Stdout = cmd.OutOrStdout()
	c.Stderr = cmd.ErrOrStderr()
	c.Stdin = cmd.InOrStdin()
	if err := c.Run(); err != nil {
		return fmt.Errorf("ollama pull: %w", err)
	}
	return nil
}
