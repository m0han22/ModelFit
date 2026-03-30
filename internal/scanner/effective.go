package scanner

import "math"

// EffectiveVRAMGiB returns the VRAM budget in GiB for ranking/fit when an override is present.
// MVP rule: a single machine-wide value (--vram-override); otherwise nil (caller uses detected GPU VRAM).
func EffectiveVRAMGiB(r *HardwareReport) *float64 {
	if r == nil {
		return nil
	}
	if r.VRAMOverrideGiB != nil && *r.VRAMOverrideGiB >= 0 && !math.IsNaN(*r.VRAMOverrideGiB) {
		v := *r.VRAMOverrideGiB
		return &v
	}
	return nil
}
