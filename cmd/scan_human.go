package cmd

import (
	"io"
	"time"

	"modelpilot/internal/scanner"
	"modelpilot/internal/tui"
)

// writeScanHuman renders the scan report via the shared tui package so styling
// stays consistent with the rest of the CLI.
func writeScanHuman(w io.Writer, rep *scanner.HardwareReport, fromCache bool, cachePath string, now time.Time) {
	mode := RenderMode()
	theme := tui.ApplyGlobalStyle(mode, NoColor)
	_, _ = io.WriteString(w, tui.RenderScan(theme, tui.ScanContext{
		Report:    rep,
		FromCache: fromCache,
		CachePath: cachePath,
		Now:       now,
	}))
}
