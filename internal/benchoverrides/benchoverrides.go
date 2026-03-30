// Package benchoverrides loads optional per-model score overrides from ~/.modelpilot/bench_overrides.json.
package benchoverrides

import (
	"encoding/json"
	"fmt"
	"os"

	"modelpilot/internal/catalog"
)

// MaxFileBytes caps override file size (defense against huge JSON).
const MaxFileBytes = 1 << 20 // 1 MiB

// FileName is the file under the config directory.
const FileName = "bench_overrides.json"

// File is the on-disk JSON shape.
type File struct {
	SchemaVersion int                      `json:"schema_version"`
	Overrides     map[string]OverrideEntry `json:"overrides"`
}

// OverrideEntry replaces catalog quality/speed for one model id.
type OverrideEntry struct {
	QualityScore *float64 `json:"quality_score,omitempty"`
	SpeedScore   *float64 `json:"speed_score,omitempty"`
}

// Load reads and validates path. Missing file returns (nil, nil).
func Load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if len(b) > MaxFileBytes {
		return nil, fmt.Errorf("bench overrides: file too large (%d > %d)", len(b), MaxFileBytes)
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("bench overrides: %w", err)
	}
	if f.SchemaVersion != 1 {
		return nil, fmt.Errorf("bench overrides: unsupported schema_version %d (want 1)", f.SchemaVersion)
	}
	if f.Overrides == nil {
		f.Overrides = map[string]OverrideEntry{}
	}
	return &f, nil
}

// Apply merges bench overrides onto a catalog model copy (ranking uses updated scores).
func Apply(m catalog.Model, f *File) catalog.Model {
	if f == nil {
		return m
	}
	e, ok := f.Overrides[m.ID]
	if !ok {
		return m
	}
	out := m
	if e.QualityScore != nil {
		v := *e.QualityScore
		out.QualityScore = &v
	}
	if e.SpeedScore != nil {
		v := *e.SpeedScore
		out.SpeedScore = &v
	}
	return out
}
