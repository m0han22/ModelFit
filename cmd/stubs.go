package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(benchCmd, upgradeCmd, compareCmd, runCmd)
}

var benchCmd = &cobra.Command{
	Use:   "bench",
	Short: "Benchmark local models (not implemented yet)",
	RunE: func(cmd *cobra.Command, _ []string) error {
		return fmt.Errorf("bench: not implemented yet")
	},
}

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Suggest hardware upgrades (not implemented yet)",
	RunE: func(cmd *cobra.Command, _ []string) error {
		return fmt.Errorf("upgrade: not implemented yet")
	},
}

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Compare models or costs (not implemented yet)",
	RunE: func(cmd *cobra.Command, _ []string) error {
		return fmt.Errorf("compare: not implemented yet")
	},
}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a model with a local runtime (not implemented yet)",
	RunE: func(cmd *cobra.Command, _ []string) error {
		return fmt.Errorf("run: not implemented yet")
	},
}
