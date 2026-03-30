package compat_test

import (
	"testing"

	"modelpilot/internal/catalog"
	"modelpilot/internal/compat"
	"modelpilot/internal/scanner"
)

func TestEvaluate_fitsGPU(t *testing.T) {
	cat, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	vram := uint64(16 * 1024 * 1024 * 1024)
	hw := &scanner.HardwareReport{
		GPUs: []scanner.GPUInfo{{Index: 0, Name: "GPU", VRAMBytes: &vram}},
	}
	in := compat.Input{
		Catalog:   cat,
		Model:     mustModel(cat, "llama-3.2-3b"),
		QuantID:   "Q4_K_M",
		Hardware:  hw,
		ReserveGB: 2,
	}
	res, err := compat.Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if !res.VRAMBudgetKnown {
		t.Fatal("expected known VRAM budget")
	}
	if !res.FitsGPU {
		t.Fatalf("expected FitsGPU: %+v", res)
	}
	if res.FitScore <= 0 || res.FitScore > 1 {
		t.Fatalf("FitScore %v out of range", res.FitScore)
	}
	if res.CPUViable {
		t.Fatal("should not mark CPU when GPU fits")
	}
}

func TestEvaluate_overridePreferred(t *testing.T) {
	cat, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	big := uint64(128 * 1024 * 1024 * 1024)
	ov := 4.0
	hw := &scanner.HardwareReport{
		GPUs:            []scanner.GPUInfo{{VRAMBytes: &big}},
		VRAMOverrideGiB: &ov,
	}
	in := compat.Input{Catalog: cat, Model: mustModel(cat, "llama-3.2-3b"), QuantID: "Q4_K_M", Hardware: hw, ReserveGB: 1}
	res, err := compat.Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if !res.FitsGPU {
		t.Fatalf("expected fit with override: %+v", res)
	}
}

func TestEvaluate_unknownVRAM_cpuPath(t *testing.T) {
	cat, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	hw := &scanner.HardwareReport{
		GPUs:   []scanner.GPUInfo{{Index: 0, Name: "Apple M1", VRAMBytes: nil}},
		Memory: scanner.MemoryInfo{TotalBytes: 32 * 1024 * 1024 * 1024},
	}
	m := mustModel(cat, "llama-3.2-3b")
	in := compat.Input{Catalog: cat, Model: m, QuantID: "Q4_K_M", Hardware: hw, ReserveGB: 2}
	res, err := compat.Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if res.VRAMBudgetKnown {
		t.Fatal("expected unknown VRAM when all GPUs report nil")
	}
	if res.FitsGPU {
		t.Fatal("should not claim GPU fit")
	}
	if !res.FitsRAM {
		t.Fatal("expected RAM ok")
	}
	if !res.CPUViable {
		t.Fatal("expected CPU viable for cpu_ok model")
	}
	const cpuPartialFitScore = 0.35
	if res.FitScore != cpuPartialFitScore {
		t.Fatalf("want partial CPU score, got %v", res.FitScore)
	}
}

func TestEvaluate_minRAMBlocks(t *testing.T) {
	cat, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	vram := uint64(64 * 1024 * 1024 * 1024)
	hw := &scanner.HardwareReport{
		GPUs:   []scanner.GPUInfo{{VRAMBytes: &vram}},
		Memory: scanner.MemoryInfo{TotalBytes: 4 * 1024 * 1024 * 1024},
	}
	m := mustModel(cat, "llama-3.1-8b")
	in := compat.Input{Catalog: cat, Model: m, QuantID: "Q4_K_M", Hardware: hw, ReserveGB: 0}
	res, err := compat.Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if res.FitsRAM {
		t.Fatal("expected RAM insufficient")
	}
	if res.CPUViable {
		t.Fatal("CPU should not be viable without RAM")
	}
}

func TestUsableVRAMBytes(t *testing.T) {
	const gib = 1024 * 1024 * 1024
	if u := compat.UsableVRAMBytes(10*gib, 2); u != 8*gib {
		t.Fatalf("got %d want %d", u, 8*gib)
	}
	if u := compat.UsableVRAMBytes(2*gib, 2); u != 0 {
		t.Fatalf("got %d", u)
	}
}

func TestTotalGPUVRAMBytes(t *testing.T) {
	const gib = 1024 * 1024 * 1024
	a := uint64(8 * gib)
	b := uint64(8 * gib)
	hw := &scanner.HardwareReport{GPUs: []scanner.GPUInfo{{VRAMBytes: &a}, {VRAMBytes: &b}}}
	got, ok := compat.TotalGPUVRAMBytes(hw)
	if !ok || got != 16*gib {
		t.Fatalf("got %d ok=%v", got, ok)
	}
}

func mustModel(c *catalog.Catalog, id string) catalog.Model {
	m, ok := c.GetModel(id)
	if !ok {
		panic(id)
	}
	return m
}
