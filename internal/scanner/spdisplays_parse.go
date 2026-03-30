package scanner

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ParseSPDisplaysJSON parses system_profiler SPDisplaysDataType -json output.
// VRAM is often missing on Apple Silicon (unified memory); entries may have Name set and VRAMBytes nil.
func ParseSPDisplaysJSON(data []byte) ([]GPUInfo, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	raw, ok := root["SPDisplaysDataType"]
	if !ok {
		return nil, nil
	}
	var displays []map[string]interface{}
	if err := json.Unmarshal(raw, &displays); err != nil {
		return nil, err
	}
	var out []GPUInfo
	for i, d := range displays {
		name := displayNameFromMap(d)
		if name == "" {
			name = "Unknown display adapter"
		}
		var vram *uint64
		if b, ok := displayVRAMFromMap(d); ok {
			vram = &b
		}
		out = append(out, GPUInfo{Index: i, Name: name, VRAMBytes: vram})
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func displayNameFromMap(d map[string]interface{}) string {
	for _, k := range []string{"sppci_model", "_name", "sppci_device_type"} {
		if v, ok := d[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func displayVRAMFromMap(d map[string]interface{}) (uint64, bool) {
	for _, k := range []string{"spdisplays_vram", "spdisplays_vram_shared", "vram", "VRAM"} {
		switch v := d[k].(type) {
		case string:
			if b, ok := parseAppleVRAMString(v); ok {
				return b, true
			}
		case float64:
			return uint64(v), true
		}
	}
	return 0, false
}

// parseAppleVRAMString handles strings like "8 GB", "8192 MB", "16 GB (Apple)".
func parseAppleVRAMString(s string) (uint64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, "N/A") {
		return 0, false
	}
	if i := strings.IndexByte(s, '('); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	fields := strings.Fields(s)
	if len(fields) < 2 {
		return 0, false
	}
	n, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, false
	}
	u := strings.ToLower(strings.TrimSuffix(fields[1], "."))
	switch u {
	case "gb", "gib":
		return uint64(n * float64(1024*1024*1024)), true
	case "mb", "mib":
		return uint64(n * float64(1024*1024)), true
	case "kb", "kib":
		return uint64(n * float64(1024)), true
	default:
		return 0, false
	}
}
