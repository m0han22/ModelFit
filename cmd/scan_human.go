package cmd

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"

	"modelpilot/internal/scanner"
)

// writeScanHuman prints a plain, label-oriented summary (no tablewriter).
func writeScanHuman(w io.Writer, rep *scanner.HardwareReport, fromCache bool, cachePath string, now time.Time) {
	var b strings.Builder
	fmt.Fprintf(&b, "=== Hardware scan ===\n\n")

	if fromCache {
		fmt.Fprintln(&b, "Source:    cached hardware.json")
		fmt.Fprintf(&b, "Cache:     %s\n", cachePath)
		if ts, err := scanner.ScanTimestamp(rep); err == nil {
			age := now.Sub(ts).Round(time.Second)
			fmt.Fprintf(&b, "Cache age: %s (TTL %s)\n", age, scanner.DefaultCacheTTL)
		}
	} else {
		fmt.Fprintln(&b, "Source:    live scan (just written)")
		fmt.Fprintf(&b, "Cache:     %s\n", cachePath)
	}

	fmt.Fprintln(&b)
	if rep.Host.Hostname != "" || rep.Host.OS != "" {
		fmt.Fprintf(&b, "Host:      %s (%s)\n", rep.Host.Hostname, rep.Host.OS)
	}
	if rep.Host.KernelVersion != "" {
		fmt.Fprintf(&b, "Kernel:    %s\n", rep.Host.KernelVersion)
	}

	fmt.Fprintf(&b, "CPU:       %s (%d logical cores", rep.CPU.ModelName, rep.CPU.LogicalCores)
	if rep.CPU.PhysicalCores > 0 {
		fmt.Fprintf(&b, ", %d physical", rep.CPU.PhysicalCores)
	}
	fmt.Fprintln(&b, ")")

	fmt.Fprintf(&b, "Memory:    %s total\n", scanner.FormatBytesGiB(rep.Memory.TotalBytes))

	if len(rep.GPUs) == 0 {
		fmt.Fprintln(&b, "GPUs:      (none detected)")
	} else {
		cyan := color.New(color.FgCyan).SprintFunc()
		fmt.Fprintf(&b, "%s\n", cyan("GPUs"))
		tw := tablewriter.NewWriter(&b)
		tw.SetHeader([]string{"#", "Name", "VRAM"})
		tw.SetBorder(false)
		tw.SetColumnSeparator("  ")
		for _, g := range rep.GPUs {
			tw.Append([]string{
				fmt.Sprintf("%d", g.Index),
				g.Name,
				scanner.FormatGPUVRAM(g),
			})
		}
		tw.Render()
		fmt.Fprintln(&b)
	}

	if rep.VRAMOverrideGiB != nil {
		fmt.Fprintf(&b, "\nVRAM override (fit/ranking): %.2f GiB\n", *rep.VRAMOverrideGiB)
	}

	if rep.Platform != nil {
		var hints []string
		if rep.Platform.MetalAvailable {
			hints = append(hints, "Metal")
		}
		if rep.Platform.CudaAvailable {
			hints = append(hints, "CUDA")
		}
		if rep.Platform.RocmAvailable {
			hints = append(hints, "ROCm")
		}
		if len(hints) > 0 {
			fmt.Fprintf(&b, "\nPlatform:  %s\n", strings.Join(hints, ", "))
		}
	}

	fmt.Fprintf(&b, "\nSchema:    %d\n", rep.SchemaVersion)
	if rep.ScannedAt != "" {
		fmt.Fprintf(&b, "Scanned at: %s\n", rep.ScannedAt)
	} else if rep.GeneratedAt != "" {
		fmt.Fprintf(&b, "Generated:  %s\n", rep.GeneratedAt)
	}

	if fromCache {
		fmt.Fprintln(&b, "\nRun with --refresh to rescan.")
	}

	_, _ = io.WriteString(w, b.String())
}
