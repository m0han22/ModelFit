package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"modelpilot/internal/catalog"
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
	cyan := color.New(color.FgCyan).SprintFunc()
	fmt.Fprintf(cmd.OutOrStdout(), "Query %s — %d match(es)\n\n", cyan(args[0]), len(hits))
	table := tablewriter.NewWriter(cmd.OutOrStdout())
	table.SetHeader([]string{"ID", "Family", "Ollama", "Tasks"})
	table.SetBorder(false)
	for _, m := range hits {
		table.Append([]string{m.ID, m.Family, m.OllamaName, strings.Join(m.Tasks, ",")})
	}
	table.Render()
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
