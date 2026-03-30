package scanner_test

import (
	"testing"

	"modelpilot/internal/scanner"
)

func TestEffectiveVRAMGiB(t *testing.T) {
	v := 12.0
	r := &scanner.HardwareReport{VRAMOverrideGiB: &v}
	got := scanner.EffectiveVRAMGiB(r)
	if got == nil || *got != 12 {
		t.Fatalf("got %v", got)
	}
	if scanner.EffectiveVRAMGiB(&scanner.HardwareReport{}) != nil {
		t.Fatal("want nil without override")
	}
}
