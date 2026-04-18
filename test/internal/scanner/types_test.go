package scanner_test

import (
	"encoding/json"
	"testing"

	"modelpilot/internal/scanner"
)

func TestHardwareReport_JSON_roundTrip(t *testing.T) {
	vram := uint64(12 * 1024 * 1024 * 1024)
	ov := 24.0
	orig := scanner.HardwareReport{
		SchemaVersion:   scanner.SchemaVersion,
		GeneratedAt:     "2026-03-29T12:00:00Z",
		ScannedAt:       "2026-03-29T12:00:00Z",
		VRAMOverrideGiB: &ov,
		Host: scanner.HostInfo{
			Hostname:      "testbox",
			OS:            "darwin",
			KernelVersion: "24.0.0",
		},
		CPU: scanner.CPUInfo{
			ModelName:     "Apple M1",
			LogicalCores:  8,
			PhysicalCores: 4,
		},
		Memory: scanner.MemoryInfo{TotalBytes: 16 * 1024 * 1024 * 1024},
		GPUs: []scanner.GPUInfo{
			{Index: 0, Name: "Apple M1", VRAMBytes: &vram},
			{Index: 1, Name: "Unknown iGPU", VRAMBytes: nil},
		},
		Platform: &scanner.PlatformFlags{MetalAvailable: true},
	}

	data, err := json.MarshalIndent(&orig, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	var back scanner.HardwareReport
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.SchemaVersion != orig.SchemaVersion {
		t.Fatalf("SchemaVersion = %d", back.SchemaVersion)
	}
	if back.CPU.ModelName != orig.CPU.ModelName {
		t.Fatalf("CPU model = %q", back.CPU.ModelName)
	}
	if len(back.GPUs) != 2 || back.GPUs[1].VRAMBytes != nil {
		t.Fatalf("GPU VRAM unknown: %+v", back.GPUs[1])
	}
	if back.Platform == nil || !back.Platform.MetalAvailable {
		t.Fatalf("Platform flags: %+v", back.Platform)
	}
	if back.VRAMOverrideGiB == nil || *back.VRAMOverrideGiB != ov {
		t.Fatalf("VRAMOverrideGiB = %v", back.VRAMOverrideGiB)
	}
	if back.ScannedAt != orig.ScannedAt {
		t.Fatalf("ScannedAt = %q", back.ScannedAt)
	}
}
