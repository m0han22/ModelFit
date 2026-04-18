package scanner_test

import (
	"encoding/json"
	"testing"

	"modelpilot/internal/scanner"
)

func TestFormatBytesGiB(t *testing.T) {
	if s := scanner.FormatBytesGiB(2 * 1024 * 1024 * 1024); s != "2.0 GiB" {
		t.Fatalf("%q", s)
	}
}

func TestScanJSON_stableShape(t *testing.T) {
	enc := scanner.ScanJSON{
		Cached: true,
		Report: &scanner.HardwareReport{SchemaVersion: 1, Memory: scanner.MemoryInfo{TotalBytes: 8}},
	}
	if _, err := json.Marshal(enc); err != nil {
		t.Fatal(err)
	}
}
