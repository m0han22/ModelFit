package scanner

import (
	"context"
	"runtime"
)

// DetectGPUs collects GPUs using NVIDIA nvidia-smi (all OS when drivers are installed) and,
// on macOS, system_profiler SPDisplaysDataType for Apple / integrated GPUs.
//
// When a probe is unavailable or returns no usable data, that source is skipped (not an error).
// VRAM may be nil when the OS does not report a discrete VRAM size (common on Apple Silicon unified memory).
func DetectGPUs(ctx context.Context) ([]GPUInfo, error) {
	var merged []GPUInfo

	if nvidia, _ := detectNVIDIA(ctx); len(nvidia) > 0 {
		merged = append(merged, nvidia...)
	}

	if runtime.GOOS == "darwin" {
		if apple, _ := detectDarwinDisplays(ctx); len(apple) > 0 {
			merged = append(merged, apple...)
		}
	}

	for i := range merged {
		merged[i].Index = i
	}
	return merged, nil
}
