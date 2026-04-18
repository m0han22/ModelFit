package catalog

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

func validatePayloadSize(modelsJSON, quantsJSON []byte) error {
	n := len(modelsJSON) + len(quantsJSON)
	if n > MaxCatalogPayloadBytes {
		return fmt.Errorf("catalog: combined JSON size %d bytes exceeds limit %d", n, MaxCatalogPayloadBytes)
	}
	return nil
}

func validateModelsFile(m *ModelsFile) error {
	if m == nil {
		return fmt.Errorf("catalog: models: nil")
	}
	if m.SchemaVersion != 1 {
		return fmt.Errorf("catalog: models: unsupported schema_version %d (want 1)", m.SchemaVersion)
	}
	if len(m.Models) > MaxModels {
		return fmt.Errorf("catalog: models: too many entries (%d > %d)", len(m.Models), MaxModels)
	}
	for i := range m.Models {
		if err := validateModel(i, &m.Models[i]); err != nil {
			return err
		}
	}
	return nil
}

func validateModel(i int, m *Model) error {
	if m == nil {
		return fmt.Errorf("catalog: models[%d]: nil", i)
	}
	if m.ID == "" {
		return fmt.Errorf("catalog: models[%d]: empty id", i)
	}
	if err := validateCatalogToken("models["+strconv.Itoa(i)+"].id", m.ID); err != nil {
		return err
	}
	if m.Family == "" {
		return fmt.Errorf("catalog: models[%d] %q: empty family", i, m.ID)
	}
	if err := validateStringField("family", m.Family); err != nil {
		return fmt.Errorf("catalog: models[%d] %q: %w", i, m.ID, err)
	}
	if m.Tasks == nil {
		return fmt.Errorf("catalog: models[%d] %q: tasks must be present (use [] if empty)", i, m.ID)
	}
	if len(m.Tasks) > MaxTasksPerModel {
		return fmt.Errorf("catalog: models[%d] %q: too many tasks", i, m.ID)
	}
	for j, t := range m.Tasks {
		if err := validateStringField("task", t); err != nil {
			return fmt.Errorf("catalog: models[%d] %q tasks[%d]: %w", i, m.ID, j, err)
		}
	}
	if math.IsNaN(m.ParamsB) || math.IsInf(m.ParamsB, 0) || m.ParamsB <= 0 {
		return fmt.Errorf("catalog: models[%d] %q: params_b must be a finite number > 0", i, m.ID)
	}
	if m.ContextWindow <= 0 || m.ContextWindow > 1_000_000_000 {
		return fmt.Errorf("catalog: models[%d] %q: context_window out of range", i, m.ID)
	}
	if !ValidOllamaName(m.OllamaName) {
		return fmt.Errorf("catalog: models[%d] %q: invalid ollama_name %q (allowed: %s)", i, m.ID, m.OllamaName, ollamaNamePattern.String())
	}
	if m.QualityScore != nil {
		if math.IsNaN(*m.QualityScore) || math.IsInf(*m.QualityScore, 0) {
			return fmt.Errorf("catalog: models[%d] %q: quality_score must be finite", i, m.ID)
		}
	}
	if m.SpeedScore != nil {
		if math.IsNaN(*m.SpeedScore) || math.IsInf(*m.SpeedScore, 0) {
			return fmt.Errorf("catalog: models[%d] %q: speed_score must be finite", i, m.ID)
		}
	}
	return nil
}

func validateQuantsFile(q *QuantsFile) error {
	if q == nil {
		return fmt.Errorf("catalog: quants: nil")
	}
	if q.SchemaVersion != 1 {
		return fmt.Errorf("catalog: quants: unsupported schema_version %d (want 1)", q.SchemaVersion)
	}
	if len(q.Tiers) == 0 {
		return fmt.Errorf("catalog: quants: need at least one tier")
	}
	if len(q.Tiers) > MaxQuantsTiers {
		return fmt.Errorf("catalog: quants: too many tiers (%d > %d)", len(q.Tiers), MaxQuantsTiers)
	}
	for i := range q.Tiers {
		t := &q.Tiers[i]
		if t.ID == "" {
			return fmt.Errorf("catalog: quants: tier at index %d has empty id", i)
		}
		if err := validateCatalogToken(fmt.Sprintf("quants.tiers[%d].id", i), t.ID); err != nil {
			return err
		}
		if math.IsNaN(t.GibPerParamB) || math.IsInf(t.GibPerParamB, 0) || t.GibPerParamB <= 0 {
			return fmt.Errorf("catalog: quants: tier %q: gib_per_param_b must be finite and > 0", t.ID)
		}
		if err := validateStringField("notes", t.Notes); err != nil {
			return fmt.Errorf("catalog: quants: tier %q: %w", t.ID, err)
		}
	}
	if err := validateStringField("derivation", q.Derivation); err != nil {
		return err
	}
	return nil
}

func validateCatalogToken(field, value string) error {
	if !ValidOllamaName(value) {
		return fmt.Errorf("%s: invalid token %q (allowed: %s)", field, value, ollamaNamePattern.String())
	}
	return nil
}

func validateStringField(name, s string) error {
	if strings.Contains(s, "\x00") {
		return fmt.Errorf("%s: contains NUL", name)
	}
	if utf8.ValidString(s) && len(s) <= MaxStringField {
		return nil
	}
	if !utf8.ValidString(s) {
		return fmt.Errorf("%s: invalid UTF-8", name)
	}
	return fmt.Errorf("%s: exceeds max length %d", name, MaxStringField)
}
