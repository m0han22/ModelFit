package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SearchRow struct {
	ID         string
	Family     string
	OllamaName string
	Tasks      []string
}

type SearchResult struct {
	InstallRequested bool
	ModelID          string
	OllamaName       string
}

type searchModel struct {
	theme    Theme
	keys     KeyMap
	help     help.Model
	filter   textinput.Model
	table    table.Model
	rows     []SearchRow
	filtered []SearchRow
	query    string
	width    int
	height   int
	showFull bool
	result   SearchResult
}

func RunSearch(query string, rows []SearchRow) (SearchResult, error) {
	theme := DefaultTheme(DetectProfile(), ColorEnabled(false))
	m := newSearchModel(query, rows, theme)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return SearchResult{}, err
	}
	if sm, ok := final.(searchModel); ok {
		return sm.result, nil
	}
	return SearchResult{}, nil
}

func newSearchModel(query string, rows []SearchRow, theme Theme) searchModel {
	ti := textinput.New()
	ti.Placeholder = "Filter results…"
	ti.Prompt = "/ "
	ti.CharLimit = 64
	ti.SetValue(query)
	m := searchModel{
		theme:    theme,
		keys:     DefaultKeys(),
		help:     help.New(),
		filter:   ti,
		rows:     rows,
		showFull: true,
	}
	m.applyFilter()
	return m
}

func (m searchModel) Init() tea.Cmd { return nil }

func (m searchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.rebuildLayout()
		return m, nil
	case tea.KeyMsg:
		if m.showFull {
			m.showFull = false
			m.rebuildLayout()
		}
		if m.filter.Focused() {
			switch msg.String() {
			case "esc":
				m.filter.Blur()
				return m, nil
			case "enter":
				m.filter.Blur()
				m.applyFilter()
				m.rebuildRows()
				return m, nil
			}
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.applyFilter()
			m.rebuildRows()
			return m, cmd
		}
		switch msg.String() {
		case "/":
			m.filter.Focus()
			return m, textinput.Blink
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.help.ShowAll = !m.help.ShowAll
			m.rebuildLayout()
			return m, nil
		case "enter":
			if len(m.filtered) > 0 {
				idx := m.table.Cursor()
				if idx >= 0 && idx < len(m.filtered) {
					sel := m.filtered[idx]
					m.result = SearchResult{
						InstallRequested: true,
						ModelID:          sel.ID,
						OllamaName:       sel.OllamaName,
					}
					return m, tea.Quit
				}
			}
		}
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *searchModel) rebuildLayout() {
	w := m.width
	if w <= 0 {
		w = 100
	}
	h := m.height
	if h <= 0 {
		h = 30
	}
	headerLines := 3
	if m.showFull {
		headerLines = 9
	}
	footerLines := 2
	if m.help.ShowAll {
		footerLines = 4
	}
	tableHeight := h - headerLines - footerLines - 2
	if tableHeight < 6 {
		tableHeight = 6
	}

	cols := []table.Column{
		{Title: "ID", Width: tableFit(w, 0.30, 16)},
		{Title: "Family", Width: tableFit(w, 0.15, 10)},
		{Title: "Ollama", Width: tableFit(w, 0.25, 14)},
		{Title: "Tasks", Width: tableFit(w, 0.25, 14)},
	}
	m.table = table.New(
		table.WithColumns(cols),
		table.WithFocused(true),
		table.WithHeight(tableHeight),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(m.theme.GradientStart).
		Bold(true)
	s.Selected = s.Selected.Foreground(lipgloss.Color("#1a1b26")).
		Background(m.theme.GradientStart).
		Bold(true)
	m.table.SetStyles(s)
	m.rebuildRows()
}

func (m *searchModel) rebuildRows() {
	rows := make([]table.Row, 0, len(m.filtered))
	for _, r := range m.filtered {
		rows = append(rows, table.Row{
			r.ID,
			r.Family,
			r.OllamaName,
			strings.Join(r.Tasks, ", "),
		})
	}
	m.table.SetRows(rows)
}

func (m *searchModel) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if q == "" {
		m.filtered = append([]SearchRow(nil), m.rows...)
		return
	}
	out := m.filtered[:0]
	for _, r := range m.rows {
		if strings.Contains(strings.ToLower(r.ID), q) ||
			strings.Contains(strings.ToLower(r.Family), q) ||
			strings.Contains(strings.ToLower(r.OllamaName), q) {
			out = append(out, r)
			continue
		}
		for _, t := range r.Tasks {
			if strings.Contains(strings.ToLower(t), q) {
				out = append(out, r)
				break
			}
		}
	}
	m.filtered = append([]SearchRow(nil), out...)
}

func (m searchModel) View() string {
	var header strings.Builder
	if m.showFull {
		header.WriteString(Banner(m.theme))
		header.WriteString("\n")
	} else {
		header.WriteString(BannerCompact(m.theme))
		header.WriteString("\n")
	}
	header.WriteString(m.filter.View())
	header.WriteString("\n")
	return header.String() + "\n" + m.table.View() + "\n" + m.help.View(m.keys)
}

// RenderSearchStatic renders static search results.
func RenderSearchStatic(theme Theme, query string, rows []SearchRow) string {
	var b strings.Builder
	b.WriteString(Banner(theme))
	b.WriteString("\n\n")
	line := "query: " + query
	if theme.Color {
		line = theme.Muted.Render(line)
	}
	b.WriteString(line)
	b.WriteString("\n\n")

	tableRows := make([][]string, 0, len(rows))
	for _, r := range rows {
		tableRows = append(tableRows, []string{
			r.ID,
			r.Family,
			r.OllamaName,
			strings.Join(r.Tasks, ", "),
		})
	}
	t := Table{
		Headers: []string{"ID", "Family", "Ollama", "Tasks"},
		Rows:    tableRows,
	}
	b.WriteString(t.Render(theme))
	return b.String()
}
