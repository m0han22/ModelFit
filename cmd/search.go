package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"modelpilot/internal/catalog"
	"modelpilot/internal/tui"
)

var searchCmd = &cobra.Command{
	Use:   "search QUERY",
	Short: "Search catalog models (id, family, ollama name, tasks)",
	Args:  cobra.ExactArgs(1),
	RunE:  runSearch,
}

func init() {
	rootCmd.AddCommand(searchCmd)
}

func runSearch(cmd *cobra.Command, args []string) error {
	if AppCatalog == nil {
		return fmt.Errorf("catalog not loaded")
	}
	q := strings.ToLower(strings.TrimSpace(args[0]))
	if q == "" {
		return fmt.Errorf("empty query")
	}
	var hits []catalog.Model
	for _, m := range AppCatalog.ListModels() {
		if modelMatchesQuery(m, q) {
			hits = append(hits, m)
		}
	}
	if JSON {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(struct {
			Query string          `json:"query"`
			Hits  []catalog.Model `json:"hits"`
		}{Query: args[0], Hits: hits})
	}
	if len(hits) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No matches.")
		return nil
	}
	mode := RenderMode()
	theme := tui.ApplyGlobalStyle(mode, NoColor)
	rows := make([]tui.SearchRow, 0, len(hits))
	for _, m := range hits {
		rows = append(rows, tui.SearchRow{
			ID:         m.ID,
			Family:     m.Family,
			OllamaName: m.OllamaName,
			Tasks:      m.Tasks,
		})
	}
	if mode == tui.ModeTUI {
		res, err := tui.RunSearch(args[0], rows)
		if err != nil {
			return err
		}
		if res.InstallRequested && res.OllamaName != "" {
			return runTUIInstall(res.OllamaName)
		}
		return nil
	}
	_, _ = io.WriteString(cmd.OutOrStdout(), tui.RenderSearchStatic(theme, args[0], rows))
	return nil
}

func modelMatchesQuery(m catalog.Model, q string) bool {
	if strings.Contains(strings.ToLower(m.ID), q) {
		return true
	}
	if strings.Contains(strings.ToLower(m.Family), q) {
		return true
	}
	if strings.Contains(strings.ToLower(m.OllamaName), q) {
		return true
	}
	for _, t := range m.Tasks {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	return false
}
