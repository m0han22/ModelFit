package scanner

import (
	"context"
	"runtime"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

// BuildHardwareReport collects host, CPU, memory, and GPUs, then attaches VRAMOverrideGiB when set.
// vramOverrideGiB non-nil means the CLI set --vram-override (GiB) for a single machine-wide fit budget.
func BuildHardwareReport(ctx context.Context, vramOverrideGiB *float64) (*HardwareReport, error) {
	hinfo, err := host.InfoWithContext(ctx)
	if err != nil {
		return nil, err
	}
	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, err
	}
	logical, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		return nil, err
	}
	physical, err := cpu.CountsWithContext(ctx, false)
	if err != nil {
		return nil, err
	}
	cpus, err := cpu.InfoWithContext(ctx)
	if err != nil {
		return nil, err
	}
	model := ""
	if len(cpus) > 0 {
		model = cpus[0].ModelName
	}
	var mhz float64
	if len(cpus) > 0 {
		mhz = cpus[0].Mhz
	}

	gpus, err := DetectGPUs(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	rep := &HardwareReport{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   now,
		ScannedAt:     now,
		Host: HostInfo{
			Hostname:       hinfo.Hostname,
			OS:             hinfo.OS,
			PlatformFamily: hinfo.PlatformFamily,
			KernelVersion:  hinfo.KernelVersion,
		},
		CPU: CPUInfo{
			ModelName:     model,
			PhysicalCores: int(physical),
			LogicalCores:  int(logical),
			Mhz:           mhz,
		},
		Memory:   MemoryInfo{TotalBytes: vm.Total},
		GPUs:     gpus,
		Platform: platformFlagsFor(runtime.GOOS, gpus),
	}
	if vramOverrideGiB != nil {
		v := *vramOverrideGiB
		rep.VRAMOverrideGiB = &v
	}
	return rep, nil
}

func platformFlagsFor(goos string, gpus []GPUInfo) *PlatformFlags {
	p := &PlatformFlags{}
	if goos == "darwin" {
		p.MetalAvailable = true
	}
	for _, g := range gpus {
		if strings.Contains(strings.ToLower(g.Name), "nvidia") {
			p.CudaAvailable = true
			break
		}
	}
	if !p.MetalAvailable && !p.CudaAvailable {
		return nil
	}
	return p
}
