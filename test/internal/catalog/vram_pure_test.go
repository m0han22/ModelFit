package catalog_test

import (
	"math"
	"testing"

	"modelpilot/internal/catalog"
)

func TestEstimatedVRAMGiBPure_golden(t *testing.T) {
	const bytesPerGiB = 1024 * 1024 * 1024
	tests := []struct {
		paramsB      float64
		gibPerParamB float64
		wantGib      float64
		wantBytes    uint64
	}{
		{7.0, 0.55, 3.85, 4133906022},
		{3.0, 1.0, 3.0, 3221225472},
		{8.0, 2.0, 16.0, 16 * bytesPerGiB},
		{3.8, 0.7, 2.66, 2856153252},
	}
	for _, tt := range tests {
		gib, err := catalog.EstimatedVRAMGiBPure(tt.paramsB, tt.gibPerParamB)
		if err != nil {
			t.Fatalf("params %v tierGiB/B %v: %v", tt.paramsB, tt.gibPerParamB, err)
		}
		if math.Abs(gib-tt.wantGib) > 1e-9 {
			t.Fatalf("EstimatedVRAMGiBPure(%v,%v) gib = %g want %g", tt.paramsB, tt.gibPerParamB, gib, tt.wantGib)
		}
		gotB := catalog.VRAMBytesFromGiBEstimate(gib)
		if gotB != tt.wantBytes {
			t.Fatalf("VRAMBytesFromGiBEstimate(%g) = %d want %d", gib, gotB, tt.wantBytes)
		}
	}
}

func TestEstimatedVRAMGiBPure_rejectsInvalid(t *testing.T) {
	if _, err := catalog.EstimatedVRAMGiBPure(0, 1); err == nil {
		t.Fatal("expected error")
	}
	if _, err := catalog.EstimatedVRAMGiBPure(1, 0); err == nil {
		t.Fatal("expected error")
	}
}
