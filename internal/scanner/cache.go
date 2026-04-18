package scanner

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// WriteHardwareReport writes r to path as indented JSON with mode 0600.
// It writes to a temp file in the same directory, syncs, then atomically renames to path
// so readers never see a half-written hardware.json.
func WriteHardwareReport(path string, r *HardwareReport) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".hardware-cache-*.json.tmp")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()

	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	ok = true
	return nil
}

// ReadHardwareReport loads a HardwareReport from path (e.g. config.HardwareCachePath).
func ReadHardwareReport(path string) (*HardwareReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r HardwareReport
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
