package scanner_test

import (
	"path/filepath"
	"testing"

	"modelpilot/internal/scanner"
)

func TestWriteReadHardwareReport_atomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hardware.json")

	rep := &scanner.HardwareReport{
		SchemaVersion: scanner.SchemaVersion,
		GeneratedAt:   "2026-03-29T12:00:00Z",
		ScannedAt:     "2026-03-29T12:00:00Z",
		Memory:        scanner.MemoryInfo{TotalBytes: 8},
	}
	if err := scanner.WriteHardwareReport(path, rep); err != nil {
		t.Fatal(err)
	}
	back, err := scanner.ReadHardwareReport(path)
	if err != nil {
		t.Fatal(err)
	}
	if back.ScannedAt != rep.ScannedAt || back.Memory.TotalBytes != 8 {
		t.Fatalf("%+v", back)
	}
}
