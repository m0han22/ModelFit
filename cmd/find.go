package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"modelpilot/internal/benchoverrides"
	"modelpilot/internal/catalog"
	"modelpilot/internal/ollama"
	"modelpilot/internal/quant"
	"modelpilot/internal/rank"
	"modelpilot/internal/scanner"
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
	if len(models) == 0 {
		if JSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(findJSONOut{
				Task: task,
				Rows: nil,
			})
		}
		fmt.Fprintln(cmd.OutOrStdout(), "No catalog models match this task filter.")
		return nil
	}

	hw, err := scanner.ReadHardwareReport(AppCfg.HardwareCachePath)
	if err != nil {
		hw = nil
	}

	bo, err := benchoverrides.Load(AppCfg.BenchOverridesPath())
	if err != nil {
		return err
	}
	_, benchStatErr := os.Stat(AppCfg.BenchOverridesPath())
	benchFilePresent := benchStatErr == nil

	ctx := context.Background()
	ollama.WarnIfInsecureHTTP(os.Stderr, AppCfg.OllamaHost)
	insecureTLS := OllamaInsecureTLSEffective()
	if insecureTLS {
		_, _ = fmt.Fprintln(os.Stderr, "warning: skipping TLS certificate verification for Ollama API (HTTPS)")
	}
	hc := ollama.NewHTTPClient(insecureTLS)
	tagNames, tagsErr := ollama.ListTagNames(ctx, AppCfg.OllamaHost, hc)

	meta := make(map[string]findRowMeta, len(models))
	cands := make([]rank.Candidate, 0, len(models))

	for _, m := range models {
		m2 := benchoverrides.Apply(m, bo)
		pr, err := quant.PickBestTier(AppCatalog, m2, hw, AppCfg.ReserveGB)
		if err != nil {
			return err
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
		}
		cands = append(cands, rank.Candidate{Model: m2, Fit: pr.Compat.FitScore})
	}

	ranked := rank.Rank(cands, rank.DefaultWeights)

	if JSON {
		return writeFindJSON(cmd, findJSONOut{
			Task:                    task,
			OllamaHost:              AppCfg.OllamaHost,
			OllamaTagsErr:           errStr(tagsErr),
			OllamaInsecureTLS:       insecureTLS,
			BenchOverridesFilePresent: benchFilePresent,
			HardwareLoaded:          hw != nil,
			Rows:                    buildFindRows(ranked, meta),
		})
	}

	writeFindHuman(cmd.OutOrStdout(), task, ranked, meta, tagsErr)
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

func writeFindHuman(w io.Writer, task string, ranked []rank.Ranked, meta map[string]findRowMeta, tagsErr error) {
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()

	var b strings.Builder
	if task != "" {
		fmt.Fprintf(&b, "Task filter: %s\n\n", task)
	} else {
		fmt.Fprintf(&b, "Task filter: (all models)\n\n")
	}
	if tagsErr != nil {
		fmt.Fprintf(&b, "%s (installed column will be empty)\n\n", red("Ollama /api/tags unavailable: "+tagsErr.Error()))
	}
	_, _ = io.WriteString(w, b.String())

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Rank", "Model", "Ollama", "Quant", "GPU", "CPU-only", "Installed", "Score"})
	table.SetBorder(false)
	table.SetColumnSeparator("  ")
	for i, row := range ranked {
		rm := meta[row.Model.ID]
		gpu := "no"
		if rm.gpuFit {
			gpu = green("yes")
		}
		cpu := "no"
		if rm.cpuOnly {
			cpu = yellow("yes")
		}
		ins := "no"
		if rm.installed {
			ins = green("yes")
		}
		table.Append([]string{
			strconv.Itoa(i + 1),
			row.Model.ID,
			row.Model.OllamaName,
			rm.tierID,
			gpu,
			cpu,
			ins,
			fmt.Sprintf("%.3f", row.Score),
		})
	}
	table.Render()
}
