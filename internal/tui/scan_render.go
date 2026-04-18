package tui

import (
	"fmt"
	"strings"
	"time"

	"modelpilot/internal/scanner"
)

type ScanContext struct {
	Report    *scanner.HardwareReport
	FromCache bool
	CachePath string
	Now       time.Time
}

func RenderScan(theme Theme, c ScanContext) string {
	rep := c.Report
	var body strings.Builder

	label := theme.Accent
	mute := theme.Muted

	if c.FromCache {
		body.WriteString(label.Render("source") + "  " + mute.Render("cached hardware.json") + "\n")
		body.WriteString(label.Render("cache ") + "  " + c.CachePath + "\n")
		if ts, err := scanner.ScanTimestamp(rep); err == nil {
			age := c.Now.Sub(ts).Round(time.Second)
			body.WriteString(label.Render("age   ") + "  " + fmt.Sprintf("%s (TTL %s)", age, scanner.DefaultCacheTTL) + "\n")
		}
	} else {
		body.WriteString(label.Render("source") + "  " + mute.Render("live scan (just written)") + "\n")
		body.WriteString(label.Render("cache ") + "  " + c.CachePath + "\n")
	}
	body.WriteString("\n")

	if rep.Host.Hostname != "" || rep.Host.OS != "" {
		body.WriteString(label.Render("host  ") + "  " + fmt.Sprintf("%s (%s)", rep.Host.Hostname, rep.Host.OS) + "\n")
	}
	if rep.Host.KernelVersion != "" {
		body.WriteString(label.Render("kernel") + "  " + rep.Host.KernelVersion + "\n")
	}
	cpuLine := fmt.Sprintf("%s (%d logical cores", rep.CPU.ModelName, rep.CPU.LogicalCores)
	if rep.CPU.PhysicalCores > 0 {
		cpuLine += fmt.Sprintf(", %d physical", rep.CPU.PhysicalCores)
	}
	cpuLine += ")"
	body.WriteString(label.Render("cpu   ") + "  " + cpuLine + "\n")
	body.WriteString(label.Render("memory") + "  " + scanner.FormatBytesGiB(rep.Memory.TotalBytes) + " total\n")

	if len(rep.GPUs) == 0 {
		body.WriteString(label.Render("gpus  ") + "  " + theme.Muted.Render("(none detected)") + "\n")
	} else {
		body.WriteString("\n")
		body.WriteString(theme.Accent.Render("GPUs") + "\n")
		rows := make([][]string, 0, len(rep.GPUs))
		for _, g := range rep.GPUs {
			rows = append(rows, []string{
				fmt.Sprintf("%d", g.Index),
				g.Name,
				scanner.FormatGPUVRAM(g),
			})
		}
		t := Table{
			Headers: []string{"#", "Name", "VRAM"},
			Rows:    rows,
			Aligns:  []Align{AlignRight, AlignLeft, AlignRight},
		}
		body.WriteString(t.Render(theme))
	}

	if rep.VRAMOverrideGiB != nil {
		body.WriteString(fmt.Sprintf("\n%s  %.2f GiB\n", theme.Accent.Render("vram override"), *rep.VRAMOverrideGiB))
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
			body.WriteString("\n" + theme.Accent.Render("platform") + "  " + strings.Join(hints, ", ") + "\n")
		}
	}

	body.WriteString("\n")
	body.WriteString(theme.Muted.Render(fmt.Sprintf("schema %d", rep.SchemaVersion)))
	if rep.ScannedAt != "" {
		body.WriteString(theme.Muted.Render("  ·  scanned " + rep.ScannedAt))
	} else if rep.GeneratedAt != "" {
		body.WriteString(theme.Muted.Render("  ·  generated " + rep.GeneratedAt))
	}
	body.WriteString("\n")

	if c.FromCache {
		body.WriteString("\n" + theme.Footer.Render("run with --refresh to rescan.") + "\n")
	}

	title := theme.Title.Render("Hardware scan")
	if theme.Color {
		return title + "\n\n" + Panel(theme, "", body.String())
	}
	return "=== Hardware scan ===\n\n" + body.String()
}
