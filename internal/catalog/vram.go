package catalog

import (
	"fmt"
	"math"
)

// Binary GiB → bytes (1024³). Quants JSON expresses size in GiB per the derivation string.
const bytesPerGiB = 1024 * 1024 * 1024

// EstimatedVRAMGiBPure returns params_b × gib_per_param_b in GiB (no catalog lookup).
// Use VRAMBytesFromGiBEstimate to convert to bytes. Reserve/headroom belongs at the call site.
func EstimatedVRAMGiBPure(paramsB, gibPerParamB float64) (float64, error) {
	if math.IsNaN(paramsB) || math.IsInf(paramsB, 0) || paramsB <= 0 {
		return 0, fmt.Errorf("catalog: params_b must be finite and > 0")
	}
	if math.IsNaN(gibPerParamB) || math.IsInf(gibPerParamB, 0) || gibPerParamB <= 0 {
		return 0, fmt.Errorf("catalog: gib_per_param_b must be finite and > 0")
	}
	return paramsB * gibPerParamB, nil
}

// VRAMBytesFromGiBEstimate converts a heuristic size in binary GiB to whole bytes (rounded).
func VRAMBytesFromGiBEstimate(gib float64) uint64 {
	return uint64(math.Round(gib * float64(bytesPerGiB)))
}

// EstimatedVRAMGiB returns params_b × gib_per_param_b for quantID (heuristic GPU footprint in GiB).
// It does not include OS/driver reserve or context KV; add ReserveGB (or similar) at the call site
// when comparing to available VRAM.
func (c *Catalog) EstimatedVRAMGiB(paramsB float64, quantID string) (float64, error) {
	if c == nil {
		return 0, fmt.Errorf("catalog: nil catalog")
	}
	if quantID == "" {
		return 0, fmt.Errorf("catalog: quant id empty")
	}
	t, ok := c.tierByID[quantID]
	if !ok {
		return 0, fmt.Errorf("catalog: unknown quant tier %q", quantID)
	}
	return EstimatedVRAMGiBPure(paramsB, t.GibPerParamB)
}

// VRAMBytes is EstimatedVRAMGiB converted to bytes (binary GiB, rounded to nearest integer byte).
func (c *Catalog) VRAMBytes(paramsB float64, quantID string) (uint64, error) {
	gib, err := c.EstimatedVRAMGiB(paramsB, quantID)
	if err != nil {
		return 0, err
	}
	return VRAMBytesFromGiBEstimate(gib), nil
}
