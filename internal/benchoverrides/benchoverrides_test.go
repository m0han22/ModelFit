package benchoverrides

import (
	"os"
	"path/filepath"
	"testing"

	"modelpilot/internal/catalog"
)

func TestLoad_missing(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil || f != nil {
		t.Fatalf("got %v %v", f, err)
	}
}

func TestApply(t *testing.T) {
	q := 9.0
	f := &File{SchemaVersion: 1, Overrides: map[string]OverrideEntry{
		"a": {QualityScore: &q},
	}}
	m := catalog.Model{ID: "a", OllamaName: "a:b"}
	out := Apply(m, f)
	if out.QualityScore == nil || *out.QualityScore != 9 {
		t.Fatalf("%+v", out)
	}
	out2 := Apply(catalog.Model{ID: "b"}, f)
	if out2.QualityScore != nil {
		t.Fatal("should not override")
	}
}

func TestLoad_valid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	data := `{"schema_version":1,"overrides":{"x":{"quality_score":8.0}}}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil || f == nil {
		t.Fatal(err)
	}
	if f.Overrides["x"].QualityScore == nil || *f.Overrides["x"].QualityScore != 8 {
		t.Fatalf("%+v", f)
	}
}
