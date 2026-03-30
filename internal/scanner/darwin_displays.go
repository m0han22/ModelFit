//go:build darwin

package scanner

import (
	"context"
	"os/exec"

	"modelpilot/internal/execpath"
)

// detectDarwinDisplays runs system_profiler SPDisplaysDataType -json (argv-only, no shell).
// VRAM is often absent on Apple Silicon (unified memory); then VRAMBytes stays nil (unknown for discrete VRAM).
func detectDarwinDisplays(ctx context.Context) ([]GPUInfo, error) {
	path, err := execpath.Resolve("system_profiler", execpath.SystemProfilerPaths)
	if err != nil {
		return nil, nil
	}
	cmd := exec.CommandContext(ctx, path, "SPDisplaysDataType", "-json")
	out, err := cmd.Output()
	if err != nil {
		return nil, nil
	}
	gpus, err := ParseSPDisplaysJSON(out)
	if err != nil {
		return nil, nil
	}
	return gpus, nil
}
