package tui

import (
	"fmt"

	"modelpilot/internal/scanner"
)

func FormatBytesGiB(b uint64) string {
	return scanner.FormatBytesGiB(b)
}

func FormatGPU(g scanner.GPUInfo) string {
	return scanner.FormatGPUVRAM(g)
}

func FormatScore(s float64) string {
	return fmt.Sprintf("%.2f", s)
}

func FormatPercent(f float64) string {
	return fmt.Sprintf("%3.0f%%", f*100)
}
