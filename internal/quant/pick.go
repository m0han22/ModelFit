// Package quant picks a quantization tier per catalog model against available VRAM.
package quant

import (
	"fmt"
	"sort"

	"modelpilot/internal/catalog"
	"modelpilot/internal/compat"
	"modelpilot/internal/scanner"
)

// PickResult is the outcome of choosing a tier for one model.
type PickResult struct {
	TierID string // largest tier that fits GPU VRAM; if none fit, smallest tier (lowest GiB/B) for reporting

	// GPUFit is true when TierID is the largest quant that still fits under usable VRAM (after reserve).
	GPUFit bool

	// Compat is the compat evaluation at TierID (CPU-only path uses smallest tier when GPUFit is false).
	Compat compat.Result
}

// PickBestTier returns the largest quant tier (by gib_per_param_b) that still fits in usable VRAM
// after reserve. If no tier fits on GPU, it returns the smallest tier (lowest VRAM footprint) and
// GPUFit false so callers can surface CPU-only / no-GPU paths via compat.Compat.
func PickBestTier(cat *catalog.Catalog, m catalog.Model, hw *scanner.HardwareReport, reserveGB float64) (PickResult, error) {
	if cat == nil {
		return PickResult{}, fmt.Errorf("quant: nil catalog")
	}
	tiers := append([]catalog.Tier(nil), cat.Quants.Tiers...)
	if len(tiers) == 0 {
		return PickResult{}, fmt.Errorf("quant: no tiers in catalog")
	}

	sort.Slice(tiers, func(i, j int) bool {
		return tiers[i].GibPerParamB > tiers[j].GibPerParamB
	})

	in := compat.Input{
		Catalog:   cat,
		Model:     m,
		Hardware:  hw,
		ReserveGB: reserveGB,
	}

	for _, t := range tiers {
		in.QuantID = t.ID
		r, err := compat.Evaluate(in)
		if err != nil {
			return PickResult{}, err
		}
		if r.FitsGPU {
			return PickResult{TierID: t.ID, GPUFit: true, Compat: r}, nil
		}
	}

	sort.Slice(tiers, func(i, j int) bool {
		return tiers[i].GibPerParamB < tiers[j].GibPerParamB
	})
	smallest := tiers[0]
	in.QuantID = smallest.ID
	r, err := compat.Evaluate(in)
	if err != nil {
		return PickResult{}, err
	}
	return PickResult{TierID: smallest.ID, GPUFit: false, Compat: r}, nil
}
