package scanner_test

import (
	"testing"
	"time"

	"modelpilot/internal/scanner"
)

func TestCacheFreshEnough(t *testing.T) {
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)
	r := &scanner.HardwareReport{ScannedAt: "2026-03-29T11:30:00Z"} // 30m old
	if !scanner.CacheFreshEnough(r, now, time.Hour) {
		t.Fatal("want fresh within 1h")
	}
	if scanner.CacheFreshEnough(r, now.Add(25*time.Hour), 24*time.Hour) {
		t.Fatal("want stale after 24h")
	}
}

func TestVRAMOverrideMatchesCache(t *testing.T) {
	v := 8.0
	c := &scanner.HardwareReport{VRAMOverrideGiB: &v}
	if !scanner.VRAMOverrideMatchesCache(c, &v) {
		t.Fatal("same value should match")
	}
	if scanner.VRAMOverrideMatchesCache(c, nil) {
		t.Fatal("nil cli should not match")
	}
	if !scanner.VRAMOverrideMatchesCache(&scanner.HardwareReport{}, nil) {
		t.Fatal("both nil should match")
	}
}
