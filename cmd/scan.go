package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"modelpilot/internal/scanner"
)

var scanRefresh bool

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan CPU, RAM, and GPUs and write hardware.json",
	Long: `By default, reuses hardware.json if it is newer than 24h and matches --vram-override.
Pass --refresh to force a full rescan and rewrite the cache.`,
	RunE: runScan,
}

func init() {
	scanCmd.Flags().BoolVar(&scanRefresh, "refresh", false, "force full rescan and rewrite hardware.json (ignore TTL)")
	rootCmd.AddCommand(scanCmd)
}

func runScan(cmd *cobra.Command, _ []string) error {
	if AppCfg == nil {
		return fmt.Errorf("config not loaded")
	}
	path := AppCfg.HardwareCachePath
	override := VRAMOverrideGiB()

	ctx := context.Background()
	now := time.Now()

	if !scanRefresh {
		if cached, err := scanner.ReadHardwareReport(path); err == nil {
			if scanner.CacheFreshEnough(cached, now, scanner.DefaultCacheTTL) &&
				scanner.VRAMOverrideMatchesCache(cached, override) {
				return outputScan(cmd, cached, true, now)
			}
		}
	}

	rep, err := scanner.BuildHardwareReport(ctx, override)
	if err != nil {
		return fmt.Errorf("scan: %w", err)
	}
	if err := scanner.WriteHardwareReport(path, rep); err != nil {
		return fmt.Errorf("write cache: %w", err)
	}
	return outputScan(cmd, rep, false, now)
}

func outputScan(cmd *cobra.Command, rep *scanner.HardwareReport, fromCache bool, now time.Time) error {
	if JSON {
		out := scanner.ScanJSON{Cached: fromCache, Report: rep}
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	writeScanHuman(cmd.OutOrStdout(), rep, fromCache, AppCfg.HardwareCachePath, now)
	if !fromCache {
		// Path on its own line so narrow terminals don’t wrap the label away from the full path.
		fmt.Fprintf(cmd.OutOrStdout(), "\nWrote hardware cache to:\n%s\n", AppCfg.HardwareCachePath)
	}
	return nil
}
