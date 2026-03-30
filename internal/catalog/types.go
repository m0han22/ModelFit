// Package catalog loads embedded model and quantization metadata (embedded JSON under data/).
package catalog

// Catalog is the combined models and quantization tables (from OpenDefault, Load, or LoadFS).
type Catalog struct {
	Models ModelsFile
	Quants QuantsFile

	byID     map[string]*Model // built at load; GetModel uses this
	tierByID map[string]*Tier  // built at load; VRAM helpers use this
}

// ModelsFile is the top-level shape of data/models.json.
type ModelsFile struct {
	SchemaVersion int      `json:"schema_version"`
	Models        []Model  `json:"models"`
}

// Model is one catalog entry. Scores are subjective (MVP); use for ranking only.
type Model struct {
	ID             string   `json:"id"`
	Family         string   `json:"family"`
	Tasks          []string `json:"tasks"`
	ParamsB        float64  `json:"params_b"`
	ContextWindow  int      `json:"context_window"`
	OllamaName     string   `json:"ollama_name"`
	QualityScore   *float64 `json:"quality_score,omitempty"`
	SpeedScore     *float64 `json:"speed_score,omitempty"`
	MinRAMBytes    *uint64  `json:"min_ram_bytes,omitempty"`
	CPUOK          *bool    `json:"cpu_ok,omitempty"`
}

// QuantsFile is the top-level shape of data/quants.json.
type QuantsFile struct {
	SchemaVersion int     `json:"schema_version"`
	Derivation    string  `json:"derivation,omitempty"`
	Tiers         []Tier  `json:"tiers"`
}

// Tier is one quantization band. VRAM GiB is estimated as ParamsB * GibPerParamB per model.
type Tier struct {
	ID             string  `json:"id"`
	GibPerParamB   float64 `json:"gib_per_param_b"`
	Notes          string  `json:"notes,omitempty"`
}
