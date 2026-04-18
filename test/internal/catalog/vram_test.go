package catalog_test

import (
	"math"
	"testing"

	"modelpilot/internal/catalog"
)

func TestEstimatedVRAMGiB_knownTiers(t *testing.T) {
	c, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	gib, err := c.EstimatedVRAMGiB(7.0, "Q4_K_M")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(gib-3.85) > 1e-9 {
		t.Fatalf("got %g GiB want 3.85", gib)
	}
}

func TestVRAMBytes_knownParamsAndTier(t *testing.T) {
	c, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}

	const bytesPerGiB = 1024 * 1024 * 1024

	tests := []struct {
		name    string
		paramsB float64
		tier    string
		want    uint64
	}{
		{
			name:    "7B Q4_K_M",
			paramsB: 7.0,
			tier:    "Q4_K_M",
			want:    4133906022,
		},
		{
			name:    "3B Q8_0",
			paramsB: 3.0,
			tier:    "Q8_0",
			want:    3221225472,
		},
		{
			name:    "8B F16",
			paramsB: 8.0,
			tier:    "F16",
			want:    16 * bytesPerGiB,
		},
		{
			name:    "3.8B Q5_K_M",
			paramsB: 3.8,
			tier:    "Q5_K_M",
			want:    2856153252,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.VRAMBytes(tt.paramsB, tt.tier)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("VRAMBytes(%v, %q) = %d, want %d", tt.paramsB, tt.tier, got, tt.want)
			}
		})
	}
}

func TestVRAMBytes_errors(t *testing.T) {
	c, err := catalog.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.VRAMBytes(0, "Q4_K_M"); err == nil {
		t.Fatal("expected error for params_b <= 0")
	}
	if _, err := c.VRAMBytes(1, "UNKNOWN_TIER"); err == nil {
		t.Fatal("expected error for unknown tier")
	}
	var nilCat *catalog.Catalog
	if _, err := nilCat.VRAMBytes(1, "Q4_K_M"); err == nil {
		t.Fatal("expected error for nil catalog")
	}
}
