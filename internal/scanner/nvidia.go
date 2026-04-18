package scanner

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"modelpilot/internal/execpath"
)

// detectNVIDIA runs nvidia-smi with a fixed argv (no shell). On failure or missing binary it returns (nil, nil).
func detectNVIDIA(ctx context.Context) ([]GPUInfo, error) {
	path, err := resolveNvidiaSMI()
	if err != nil {
		return nil, nil
	}
	cmd := exec.CommandContext(ctx, path,
		"--query-gpu=index,name,memory.total",
		"--format=csv,noheader",
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, nil
	}
	gpus, err := ParseNvidiaSMIOutput(string(out))
	if err != nil {
		return nil, nil
	}
	return gpus, nil
}

func resolveNvidiaSMI() (string, error) {
	return execpath.Resolve("nvidia-smi", execpath.NvidiaSMIPaths)
}

// ParseNvidiaSMIOutput parses CSV lines from nvidia-smi --query-gpu=index,name,memory.total --format=csv,noheader.
func ParseNvidiaSMIOutput(s string) ([]GPUInfo, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	r := csv.NewReader(bytes.NewReader([]byte(s)))
	r.TrimLeadingSpace = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("nvidia-smi csv: %w", err)
	}
	var out []GPUInfo
	for _, row := range records {
		if len(row) < 3 {
			continue
		}
		idx, err := strconv.Atoi(strings.TrimSpace(row[0]))
		if err != nil {
			continue
		}
		name := strings.TrimSpace(row[1])
		memStr := strings.TrimSpace(row[2])
		var vram *uint64
		if memStr != "" && !strings.EqualFold(memStr, "[N/A]") && !strings.EqualFold(memStr, "N/A") {
			if b, ok := parseMemoryAmount(memStr); ok {
				vram = &b
			}
		}
		out = append(out, GPUInfo{Index: idx, Name: name, VRAMBytes: vram})
	}
	return out, nil
}

// parseMemoryAmount understands "12345 MiB", "4096 MiB", "8 MiB".
func parseMemoryAmount(s string) (uint64, bool) {
	fields := strings.Fields(s)
	if len(fields) < 2 {
		return 0, false
	}
	n, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, false
	}
	unit := strings.ToLower(fields[1])
	var mul uint64
	switch unit {
	case "mib":
		mul = 1024 * 1024
	case "gib":
		mul = 1024 * 1024 * 1024
	case "kib":
		mul = 1024
	case "mb":
		mul = 1000 * 1000
	case "gb":
		mul = 1000 * 1000 * 1000
	default:
		return 0, false
	}
	v := uint64(n * float64(mul))
	return v, true
}
