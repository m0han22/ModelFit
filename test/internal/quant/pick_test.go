package quant_test

import (
	"testing"

	"modelpilot/internal/catalog"
	"modelpilot/internal/quant"
	"modelpilot/internal/scanner"
)

func TestPickBestTier_fitsLargestThatFits(t *testing.T) {
	cat, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	v := uint64(32 * 1024 * 1024 * 1024)
	hw := &scanner.HardwareReport{GPUs: []scanner.GPUInfo{{VRAMBytes: &v}}}
	m, _ := cat.GetModel("llama-3.2-3b")
	pr, err := quant.PickBestTier(cat, m, hw, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !pr.GPUFit {
		t.Fatal("expected GPU fit for small model + large VRAM")
	}
	if pr.TierID == "" {
		t.Fatal("empty tier")
	}
	if !pr.Compat.FitsGPU {
		t.Fatal("compat should agree")
	}
}

func TestPickBestTier_cpuOnly(t *testing.T) {
	cat, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	v := uint64(1 * 1024 * 1024 * 1024)
	hw := &scanner.HardwareReport{
		GPUs:   []scanner.GPUInfo{{VRAMBytes: &v}},
		Memory: scanner.MemoryInfo{TotalBytes: 64 * 1024 * 1024 * 1024},
	}
	m, _ := cat.GetModel("llama-3.2-3b")
	pr, err := quant.PickBestTier(cat, m, hw, 0)
	if err != nil {
		t.Fatal(err)
	}
	if pr.GPUFit {
		t.Fatal("expected no GPU tier to fit")
	}
	if pr.Compat.CPUViable != true {
		t.Fatal("expected CPU viable for llama 3.2 3b")
	}
}
