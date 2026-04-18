package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"modelpilot/internal/benchoverrides"
	"modelpilot/internal/catalog"
	"modelpilot/internal/execpath"
	"modelpilot/internal/ollama"
	"modelpilot/internal/quant"
	"modelpilot/internal/rank"
	"modelpilot/internal/scanner"
	"modelpilot/internal/tui"
)

var findTask string

var findCmd = &cobra.Command{
	Use:   "find",
	Short: "Rank catalog models for your hardware (task filter, VRAM fit, Ollama install status)",
	RunE:  runFind,
}

func init() {
	findCmd.Flags().StringVar(&findTask, "task", "", "filter by task (e.g. chat); if empty, uses default_task from config; if still empty, all models")
	rootCmd.AddCommand(findCmd)
}

// findRowMeta holds per-model columns not stored in rank.Ranked.
type findRowMeta struct {
	tierID    string
	gpuFit    bool
	cpuOnly   bool
	installed bool
	model     catalog.Model
}

func runFind(cmd *cobra.Command, _ []string) error {
	if AppCatalog == nil {
		return fmt.Errorf("catalog not loaded")
	}
	if AppCfg == nil {
		return fmt.Errorf("config not loaded")
	}

	task := strings.TrimSpace(findTask)
	if task == "" {
		task = strings.TrimSpace(AppCfg.DefaultTask)
	}

	var models []catalog.Model
	if task == "" {
		models = AppCatalog.ListModels()
	} else {
		models = AppCatalog.ModelsByTask(task)
	}

	if JSON {
		if len(models) == 0 {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(findJSONOut{Task: task})
		}
		ranked, meta, tagsErr, insecureTLS, benchPresent, hwLoaded, err := computeRanking(models)
		if err != nil {
			return err
		}
		return writeFindJSON(cmd, findJSONOut{
			Task:                      task,
			OllamaHost:                AppCfg.OllamaHost,
			OllamaTagsErr:             errStr(tagsErr),
			OllamaInsecureTLS:         insecureTLS,
			BenchOverridesFilePresent: benchPresent,
			HardwareLoaded:            hwLoaded,
			Rows:                      buildFindRows(ranked, meta),
		})
	}

	if len(models) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No catalog models match this task filter.")
		return nil
	}

	mode := RenderMode()
	theme := tui.ApplyGlobalStyle(mode, NoColor)

	if mode == tui.ModeTUI {
		loader := func(ctx context.Context) ([]tui.FindRow, error) {
			ranked, meta, tagsErr, _, _, _, err := computeRanking(models)
			if err != nil {
				return nil, err
			}
			if tagsErr != nil {
				fmt.Fprintf(os.Stderr, "ollama /api/tags unavailable: %s\n", tagsErr.Error())
			}
			return buildTUIFindRows(ranked, meta), nil
		}
		res, err := tui.RunFind(task, loader)
		if err != nil {
			return err
		}
		if res.InstallRequested && res.OllamaName != "" {
			return runTUIInstall(res.OllamaName)
		}
		return nil
	}

	ranked, meta, tagsErr, _, _, _, err := computeRanking(models)
	if err != nil {
		return err
	}
	rows := buildTUIFindRows(ranked, meta)
	_, _ = io.WriteString(cmd.OutOrStdout(), tui.RenderFindStatic(theme, task, rows, tagsErr))
	return nil
}

func computeRanking(models []catalog.Model) ([]rank.Ranked, map[string]findRowMeta, error, bool, bool, bool, error) {
	hw, err := scanner.ReadHardwareReport(AppCfg.HardwareCachePath)
	if err != nil {
		hw = nil
	}
	bo, err := benchoverrides.Load(AppCfg.BenchOverridesPath())
	if err != nil {
		return nil, nil, nil, false, false, false, err
	}
	_, benchStatErr := os.Stat(AppCfg.BenchOverridesPath())
	benchFilePresent := benchStatErr == nil

	ctx := context.Background()
	ollama.WarnIfInsecureHTTP(os.Stderr, AppCfg.OllamaHost)
	insecureTLS := OllamaInsecureTLSEffective()
	if insecureTLS {
		fmt.Fprintln(os.Stderr, "warning: skipping TLS certificate verification for Ollama API (HTTPS)")
	}
	hc := ollama.NewHTTPClient(insecureTLS)
	tagNames, tagsErr := ollama.ListTagNames(ctx, AppCfg.OllamaHost, hc)

	meta := make(map[string]findRowMeta, len(models))
	cands := make([]rank.Candidate, 0, len(models))
	for _, m := range models {
		m2 := benchoverrides.Apply(m, bo)
		pr, err := quant.PickBestTier(AppCatalog, m2, hw, AppCfg.ReserveGB)
		if err != nil {
			return nil, nil, nil, false, false, false, err
		}
		cpuOnly := !pr.GPUFit && pr.Compat.CPUViable
		inst := false
		if tagsErr == nil {
			inst = ollama.IsTagInstalled(tagNames, m2.OllamaName)
		}
		meta[m2.ID] = findRowMeta{
			tierID:    pr.TierID,
			gpuFit:    pr.GPUFit,
			cpuOnly:   cpuOnly,
			installed: inst,
			model:     m2,
		}
		cands = append(cands, rank.Candidate{Model: m2, Fit: pr.Compat.FitScore})
	}
	ranked := rank.Rank(cands, rank.DefaultWeights)
	return ranked, meta, tagsErr, insecureTLS, benchFilePresent, hw != nil, nil
}

func buildTUIFindRows(ranked []rank.Ranked, meta map[string]findRowMeta) []tui.FindRow {
	out := make([]tui.FindRow, 0, len(ranked))
	for i, row := range ranked {
		rm := meta[row.Model.ID]
		out = append(out, tui.FindRow{
			Rank:       i + 1,
			ModelID:    row.Model.ID,
			OllamaName: row.Model.OllamaName,
			QuantTier:  rm.tierID,
			FitsGPU:    rm.gpuFit,
			CPUOnly:    rm.cpuOnly,
			Installed:  rm.installed,
			Score:      row.Score,
			Family:     row.Model.Family,
			Tasks:      row.Model.Tasks,
			ParamsB:    row.Model.ParamsB,
			Context:    row.Model.ContextWindow,
		})
	}
	return out
}

func runTUIInstall(name string) error {
	if !catalog.ValidOllamaName(name) {
		return fmt.Errorf("invalid ollama name %q", name)
	}
	ollamaBin, err := execpath.ResolveOllama()
	if err != nil {
		return fmt.Errorf("ollama CLI not found: %w", err)
	}
	if tui.StdoutIsTTY() && tui.ColorEnabled(NoColor) && !NoTUI {
		return tui.RunInstall(ollamaBin, name)
	}
	c := exec.Command(ollamaBin, "pull", name)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin
	if err := c.Run(); err != nil {
		return fmt.Errorf("ollama pull: %w", err)
	}
	return nil
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func buildFindRows(ranked []rank.Ranked, meta map[string]findRowMeta) []findRowJSON {
	out := make([]findRowJSON, 0, len(ranked))
	for i, row := range ranked {
		rm := meta[row.Model.ID]
		out = append(out, findRowJSON{
			Rank:       i + 1,
			ModelID:    row.Model.ID,
			OllamaName: row.Model.OllamaName,
			QuantTier:  rm.tierID,
			FitsGPU:    rm.gpuFit,
			CPUOnly:    rm.cpuOnly,
			Installed:  rm.installed,
			Score:      row.Score,
			Fit:        row.Fit,
		})
	}
	return out
}

type findJSONOut struct {
	Task                      string        `json:"task"`
	OllamaHost                string        `json:"ollama_host,omitempty"`
	OllamaTagsErr             string        `json:"ollama_tags_error,omitempty"`
	OllamaInsecureTLS         bool          `json:"ollama_insecure_tls"`
	BenchOverridesFilePresent bool          `json:"bench_overrides_file_present"`
	HardwareLoaded            bool          `json:"hardware_loaded"`
	Rows                      []findRowJSON `json:"rows"`
}

type findRowJSON struct {
	Rank       int     `json:"rank"`
	ModelID    string  `json:"model_id"`
	OllamaName string  `json:"ollama_name"`
	QuantTier  string  `json:"quant_tier"`
	FitsGPU    bool    `json:"fits_gpu"`
	CPUOnly    bool    `json:"cpu_only"`
	Installed  bool    `json:"installed"`
	Score      float64 `json:"score"`
	Fit        float64 `json:"fit"`
}

func writeFindJSON(cmd *cobra.Command, out findJSONOut) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
