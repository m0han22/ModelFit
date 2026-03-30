package catalog_test

import (
	"testing"

	"modelpilot/internal/catalog"
)

func TestLoadEmbedded_modelsAndQuants(t *testing.T) {
	c, err := catalog.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	if c.Models.SchemaVersion != 1 {
		t.Fatalf("models schema_version = %d", c.Models.SchemaVersion)
	}
	if len(c.Models.Models) < 1 {
		t.Fatal("expected at least one model")
	}
	m := c.Models.Models[0]
	if m.ID == "" || m.OllamaName == "" || m.ParamsB <= 0 {
		t.Fatalf("invalid first model: %+v", m)
	}
	if c.Quants.SchemaVersion != 1 {
		t.Fatalf("quants schema_version = %d", c.Quants.SchemaVersion)
	}
	if len(c.Quants.Tiers) < 1 {
		t.Fatal("expected at least one tier")
	}
	for _, tier := range c.Quants.Tiers {
		if tier.ID == "" || tier.GibPerParamB <= 0 {
			t.Fatalf("invalid tier: %+v", tier)
		}
	}
}
