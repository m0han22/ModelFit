package scanner_test

import (
	"testing"

	"modelpilot/internal/scanner"
)

func TestParseNvidiaSMIOutput(t *testing.T) {
	const sample = `0, NVIDIA GeForce RTX 3080, 10240 MiB
1, NVIDIA GeForce GTX 1660 Ti, [N/A]
`
	gpus, err := scanner.ParseNvidiaSMIOutput(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 2 {
		t.Fatalf("len = %d", len(gpus))
	}
	if gpus[0].Name != "NVIDIA GeForce RTX 3080" || gpus[0].VRAMBytes == nil {
		t.Fatalf("gpu0: %+v", gpus[0])
	}
	want := uint64(10240 * 1024 * 1024)
	if *gpus[0].VRAMBytes != want {
		t.Fatalf("vram = %d", *gpus[0].VRAMBytes)
	}
	if gpus[1].VRAMBytes != nil {
		t.Fatalf("want nil VRAM for N/A, got %v", gpus[1].VRAMBytes)
	}
}

func TestParseSPDisplaysJSON(t *testing.T) {
	const json = `{
  "SPDisplaysDataType": [
    {
      "sppci_model": "Apple M1",
      "spdisplays_vram": "8 GB"
    }
  ]
}`
	gpus, err := scanner.ParseSPDisplaysJSON([]byte(json))
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 1 || gpus[0].Name != "Apple M1" {
		t.Fatalf("%+v", gpus)
	}
	if gpus[0].VRAMBytes == nil || *gpus[0].VRAMBytes != 8*1024*1024*1024 {
		t.Fatalf("vram %v", gpus[0].VRAMBytes)
	}
}

func TestParseSPDisplaysJSON_noVRAM(t *testing.T) {
	const json = `{"SPDisplaysDataType":[{"sppci_model":"Apple M1 Pro"}]}`
	gpus, err := scanner.ParseSPDisplaysJSON([]byte(json))
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 1 || gpus[0].Name != "Apple M1 Pro" || gpus[0].VRAMBytes != nil {
		t.Fatalf("%+v", gpus[0])
	}
}
