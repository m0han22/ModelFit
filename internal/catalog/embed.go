package catalog

import _ "embed"

//go:embed data/models.json
var embeddedModelsJSON []byte

//go:embed data/quants.json
var embeddedQuantsJSON []byte
