package catalog

// MaxCatalogPayloadBytes is the maximum combined size of models.json + quants.json (defense against huge JSON).
const MaxCatalogPayloadBytes = 10 * 1024 * 1024

// Bounds for arrays and string fields when loading catalog JSON.
const (
	MaxModels        = 100_000
	MaxQuantsTiers   = 4096
	MaxTasksPerModel = 256
	MaxStringField   = 4096
)
