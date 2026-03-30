// Package compat evaluates whether a catalog model fits hardware for a given quantization tier.
package compat

import (
	"fmt"
	"math"

	"modelpilot/internal/catalog"
	"modelpilot/internal/scanner"
)

const bytesPerGiB = 1024 * 1024 * 1024

// Input is everything needed to score one (model, quant tier) against a hardware snapshot.
type Input struct {
	Catalog *catalog.Catalog
	Model   catalog.Model
	QuantID string

	// Hardware is the cached scan (e.g. hardware.json). Nil treats GPU/RAM as unknown.
	Hardware *scanner.HardwareReport

	// ReserveGB is config reserve headroom in GiB (subtracted from available VRAM before comparing).
	ReserveGB float64
}

// Result is the outcome of evaluating an Input for fit and a scalar score for ranking.
type Result struct {
	FitsGPU  bool    // model at QuantID fits in usable GPU VRAM (after reserve)
	FitsRAM  bool    // system RAM meets model MinRAMBytes when specified
	CPUViable bool   // GPU does not fit but model may still run on CPU (see Model.CPUOK + FitsRAM)
	FitScore float64 // in [0,1]: GPU fit quality when FitsGPU; partial score when CPU-only; 0 otherwise

	ModelVRAMBytes  uint64 // estimated VRAM bytes for this model+tier
	UsableVRAMBytes uint64 // GPU budget after reserve (0 when unknown or fully consumed)
	VRAMBudgetKnown bool   // false when VRAM cannot be established (e.g. GPUs present but no VRAM reported)
}

// Evaluate compares estimated model VRAM (catalog.VRAMBytes) to available GPU VRAM minus ReserveGB.
// Reserve is applied at the call site: usable = max(0, availableGPUBytes − reserveBytes).
func Evaluate(in Input) (Result, error) {
	if in.Catalog == nil {
		return Result{}, fmt.Errorf("compat: nil catalog")
	}
	if in.QuantID == "" {
		return Result{}, fmt.Errorf("compat: empty quant id")
	}

	modelBytes, err := in.Catalog.VRAMBytes(in.Model.ParamsB, in.QuantID)
	if err != nil {
		return Result{}, err
	}

	avail, budgetKnown := TotalGPUVRAMBytes(in.Hardware)
	usable := UsableVRAMBytes(avail, in.ReserveGB)

	out := Result{
		ModelVRAMBytes:  modelBytes,
		UsableVRAMBytes: usable,
		VRAMBudgetKnown: budgetKnown,
	}

	out.FitsRAM = fitsRAM(in.Hardware, in.Model)
	cpuOK := in.Model.CPUOK == nil || *in.Model.CPUOK

	if budgetKnown && modelBytes <= usable {
		out.FitsGPU = true
		out.FitScore = gpuFitScore(modelBytes, usable)
		out.CPUViable = false
		return out, nil
	}

	out.FitsGPU = false
	out.FitScore = 0
	if !out.FitsGPU && cpuOK && out.FitsRAM {
		out.CPUViable = true
		out.FitScore = cpuPartialFitScore()
	}
	return out, nil
}

func fitsRAM(hw *scanner.HardwareReport, m catalog.Model) bool {
	if m.MinRAMBytes == nil {
		return true
	}
	if hw == nil {
		return false
	}
	return hw.Memory.TotalBytes >= *m.MinRAMBytes
}

func reserveBytes(reserveGiB float64) uint64 {
	if reserveGiB <= 0 || math.IsNaN(reserveGiB) || math.IsInf(reserveGiB, 0) {
		return 0
	}
	return uint64(math.Round(reserveGiB * float64(bytesPerGiB)))
}

// UsableVRAMBytes returns max(0, total − reserve) in bytes.
func UsableVRAMBytes(total uint64, reserveGiB float64) uint64 {
	r := reserveBytes(reserveGiB)
	if total <= r {
		return 0
	}
	return total - r
}

// TotalGPUVRAMBytes returns the machine-wide VRAM budget in bytes.
// Prefer scanner.EffectiveVRAMGiB (CLI override); otherwise sum known per-GPU VRAM.
// ok is false when GPUs exist but none report VRAM (e.g. Apple Silicon unified memory unknown).
func TotalGPUVRAMBytes(r *scanner.HardwareReport) (bytes uint64, ok bool) {
	if r == nil {
		return 0, false
	}
	if g := scanner.EffectiveVRAMGiB(r); g != nil {
		return catalog.VRAMBytesFromGiBEstimate(*g), true
	}
	if len(r.GPUs) == 0 {
		return 0, true
	}
	var sum uint64
	for _, gpu := range r.GPUs {
		if gpu.VRAMBytes != nil {
			sum += *gpu.VRAMBytes
		}
	}
	if sum == 0 {
		return 0, false
	}
	return sum, true
}

func gpuFitScore(modelBytes, usable uint64) float64 {
	if usable == 0 || modelBytes > usable {
		return 0
	}
	// Fraction of usable budget remaining after loading the model (higher = more headroom).
	u := float64(usable)
	return math.Max(0, math.Min(1, 1.0-float64(modelBytes)/u))
}

func cpuPartialFitScore() float64 {
	// Fixed partial score when GPU does not fit but CPU inference is allowed by catalog.
	return 0.35
}
