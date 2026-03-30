package catalog

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// OpenDefault returns the embedded catalog (models + quants JSON at build time).
func OpenDefault() (*Catalog, error) {
	return parseCatalogBytes(embeddedModelsJSON, embeddedQuantsJSON)
}

// LoadEmbedded is an alias for OpenDefault (embedded bundle only).
func LoadEmbedded() (*Catalog, error) {
	return OpenDefault()
}

// Load reads models.json and quants.json from dir using the host filesystem.
// Relative dir is resolved with filepath.Abs (against the process current working directory).
func Load(dir string) (*Catalog, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("catalog: data dir: %w", err)
	}
	return LoadFS(os.DirFS(abs), ".")
}

// LoadFiles reads models and quants JSON from explicit paths (same schema as embedded data).
// Relative paths are resolved with filepath.Abs against the process current working directory.
func LoadFiles(modelsPath, quantsPath string) (*Catalog, error) {
	mp, err := filepath.Abs(modelsPath)
	if err != nil {
		return nil, fmt.Errorf("catalog: models path: %w", err)
	}
	qp, err := filepath.Abs(quantsPath)
	if err != nil {
		return nil, fmt.Errorf("catalog: quants path: %w", err)
	}
	mb, err := os.ReadFile(mp)
	if err != nil {
		return nil, fmt.Errorf("catalog: read models %s: %w", mp, err)
	}
	qb, err := os.ReadFile(qp)
	if err != nil {
		return nil, fmt.Errorf("catalog: read quants %s: %w", qp, err)
	}
	return parseCatalogBytes(mb, qb)
}

// LoadFS reads models.json and quants.json from fsys relative to dir (use "." for FS root).
// Paths use slash separators per fs.FS conventions.
func LoadFS(fsys fs.FS, dir string) (*Catalog, error) {
	modelsPath := path.Join(dir, "models.json")
	quantsPath := path.Join(dir, "quants.json")
	mb, err := fs.ReadFile(fsys, modelsPath)
	if err != nil {
		return nil, fmt.Errorf("catalog: read %s: %w", modelsPath, err)
	}
	qb, err := fs.ReadFile(fsys, quantsPath)
	if err != nil {
		return nil, fmt.Errorf("catalog: read %s: %w", quantsPath, err)
	}
	return parseCatalogBytes(mb, qb)
}

func parseCatalogBytes(modelsJSON, quantsJSON []byte) (*Catalog, error) {
	if err := validatePayloadSize(modelsJSON, quantsJSON); err != nil {
		return nil, err
	}
	var mf ModelsFile
	if err := json.Unmarshal(modelsJSON, &mf); err != nil {
		return nil, fmt.Errorf("catalog: models.json: %w", err)
	}
	var qf QuantsFile
	if err := json.Unmarshal(quantsJSON, &qf); err != nil {
		return nil, fmt.Errorf("catalog: quants.json: %w", err)
	}
	if err := validateModelsFile(&mf); err != nil {
		return nil, err
	}
	if err := validateQuantsFile(&qf); err != nil {
		return nil, err
	}
	c := &Catalog{
		Models: mf,
		Quants: qf,
	}
	if err := c.buildIndex(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Catalog) buildIndex() error {
	c.byID = make(map[string]*Model, len(c.Models.Models))
	for i := range c.Models.Models {
		m := &c.Models.Models[i]
		if m.ID == "" {
			return fmt.Errorf("catalog: model at index %d has empty id", i)
		}
		if _, dup := c.byID[m.ID]; dup {
			return fmt.Errorf("catalog: duplicate model id %q", m.ID)
		}
		c.byID[m.ID] = m
	}

	c.tierByID = make(map[string]*Tier, len(c.Quants.Tiers))
	for i := range c.Quants.Tiers {
		t := &c.Quants.Tiers[i]
		if t.ID == "" {
			return fmt.Errorf("catalog: quant tier at index %d has empty id", i)
		}
		if _, dup := c.tierByID[t.ID]; dup {
			return fmt.Errorf("catalog: duplicate quant tier id %q", t.ID)
		}
		if t.GibPerParamB <= 0 {
			return fmt.Errorf("catalog: quant tier %q: gib_per_param_b must be > 0", t.ID)
		}
		c.tierByID[t.ID] = t
	}
	return nil
}

// ListModels returns all models in stable catalog order.
func (c *Catalog) ListModels() []Model {
	if c == nil || len(c.Models.Models) == 0 {
		return nil
	}
	out := make([]Model, len(c.Models.Models))
	copy(out, c.Models.Models)
	return out
}

// GetModel returns the model with the given id.
func (c *Catalog) GetModel(id string) (Model, bool) {
	if c == nil || id == "" {
		return Model{}, false
	}
	m, ok := c.byID[id]
	if !ok {
		return Model{}, false
	}
	return *m, true
}

// ModelsByTask returns models that list task among their tasks (case-insensitive).
func (c *Catalog) ModelsByTask(task string) []Model {
	if c == nil || task == "" {
		return nil
	}
	var out []Model
	for i := range c.Models.Models {
		m := &c.Models.Models[i]
		for _, t := range m.Tasks {
			if strings.EqualFold(t, task) {
				out = append(out, *m)
				break
			}
		}
	}
	return out
}
