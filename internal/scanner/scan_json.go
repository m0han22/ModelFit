package scanner

// ScanJSON is the stable machine-readable envelope for `scan --json`.
// Version the outer shape conservatively if fields are added; `report` is always a HardwareReport.
type ScanJSON struct {
	Cached bool            `json:"cached"`
	Report *HardwareReport `json:"report"`
}
