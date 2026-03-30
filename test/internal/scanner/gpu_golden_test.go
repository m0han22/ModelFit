package scanner_test

import (
	"embed"
	"testing"

	"modelpilot/internal/scanner"
)

//go:embed testdata/*
var gpuGolden embed.FS

// Golden files mimic `nvidia-smi --query-gpu=index,name,memory.total --format=csv,noheader`
// and `system_profiler SPDisplaysDataType -json` so CI does not need a GPU.

func TestParseNvidiaSMIOutput_goldenFile(t *testing.T) {
	data, err := gpuGolden.ReadFile("testdata/nvidia_smi_two_gpus.csv")
	if err != nil {
		t.Fatal(err)
	}
	gpus, err := scanner.ParseNvidiaSMIOutput(string(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 2 {
		t.Fatalf("len = %d", len(gpus))
	}
	if gpus[0].Name != "NVIDIA GeForce RTX 3080" || gpus[0].Index != 0 {
		t.Fatalf("gpu0: %+v", gpus[0])
	}
	want := uint64(10240 * 1024 * 1024)
	if gpus[0].VRAMBytes == nil || *gpus[0].VRAMBytes != want {
		t.Fatalf("vram = %v", gpus[0].VRAMBytes)
	}
	if gpus[1].VRAMBytes != nil {
		t.Fatalf("gpu1 VRAM want nil: %+v", gpus[1])
	}
}

func TestParseSPDisplaysJSON_goldenFile_m1(t *testing.T) {
	data, err := gpuGolden.ReadFile("testdata/spdisplays_apple_m1.json")
	if err != nil {
		t.Fatal(err)
	}
	gpus, err := scanner.ParseSPDisplaysJSON(data)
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

func TestParseSPDisplaysJSON_goldenFile_noVRAM(t *testing.T) {
	data, err := gpuGolden.ReadFile("testdata/spdisplays_apple_m1_pro_no_vram.json")
	if err != nil {
		t.Fatal(err)
	}
	gpus, err := scanner.ParseSPDisplaysJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 1 || gpus[0].Name != "Apple M1 Pro" || gpus[0].VRAMBytes != nil {
		t.Fatalf("%+v", gpus[0])
	}
}
