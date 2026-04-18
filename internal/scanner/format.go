package scanner

import "fmt"

// FormatBytesGiB formats byte count as gibibytes with one decimal place.
func FormatBytesGiB(n uint64) string {
	if n == 0 {
		return "0 GiB"
	}
	g := float64(n) / (1024 * 1024 * 1024)
	return fmt.Sprintf("%.1f GiB", g)
}

// FormatGPUVRAM returns a short VRAM description for human output.
func FormatGPUVRAM(g GPUInfo) string {
	if g.VRAMBytes == nil {
		return "unknown"
	}
	return FormatBytesGiB(*g.VRAMBytes)
}
