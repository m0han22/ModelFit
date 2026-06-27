package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type FindRow struct {
	Rank       int
	ModelID    string
	OllamaName string
	QuantTier  string
	FitsGPU    bool
	CPUOnly    bool
	Installed  bool
	Score      float64
	Family     string
	Tasks      []string
	ParamsB    float64
	Context    int
}

type FindLoader func(ctx context.Context) ([]FindRow, error)

type FindResult struct {
	InstallRequested bool
	ModelID          string
	OllamaName       string
}

type findLoadedMsg struct {
	rows []FindRow
	err  error
}

type findModel struct {
	theme     Theme
	keys      KeyMap
	help      help.Model
	spinner   spinner.Model
	filter    textinput.Model
	table     table.Model
	details   viewport.Model
	rows      []FindRow
	filtered  []FindRow
	task      string
	width     int
	height    int
	loading   bool
	err       error
	statusMsg string
	showFull  bool
	result    FindResult
	loader    FindLoader
}

func RunFind(task string, loader FindLoader) (FindResult, error) {
	theme := DefaultTheme(DetectProfile(), ColorEnabled(false))
	m := newFindModel(task, theme, loader)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return FindResult{}, err
	}
	if fm, ok := final.(findModel); ok {
		if fm.err != nil {
			return FindResult{}, fm.err
		}
		return fm.result, nil
	}
	return FindResult{}, nil
}

func newFindModel(task string, theme Theme, loader FindLoader) findModel {
	ti := textinput.New()
	ti.Placeholder = "Filter models…"
	ti.Prompt = "/ "
	ti.CharLimit = 64

	vp := viewport.New(40, 10)

	return findModel{
		theme:    theme,
		keys:     DefaultKeys(),
		help:     help.New(),
		spinner:  NewSpinner(theme),
		filter:   ti,
		details:  vp,
		task:     task,
		loading:  true,
		showFull: true,
		loader:   loader,
	}
}

func (m findModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadCmd())
}

func (m findModel) loadCmd() tea.Cmd {
	return func() tea.Msg {
		rows, err := m.loader(context.Background())
		return findLoadedMsg{rows: rows, err: err}
	}
}

func (m findModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.rebuildLayout()
		return m, nil

	case findLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.rows = msg.rows
		m.applyFilter()
		m.rebuildLayout()
		return m, nil

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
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
		switch {
		case msg.String() == "/" :
			m.filter.Focus()
			return m, textinput.Blink
		case msg.String() == "q" || msg.String() == "ctrl+c":
			return m, tea.Quit
		case msg.String() == "?":
			m.help.ShowAll = !m.help.ShowAll
			m.rebuildLayout()
			return m, nil
		case msg.String() == "enter":
			if len(m.filtered) > 0 {
				idx := m.table.Cursor()
				if idx >= 0 && idx < len(m.filtered) {
					sel := m.filtered[idx]
					m.result = FindResult{
						InstallRequested: true,
						ModelID:          sel.ModelID,
						OllamaName:       sel.OllamaName,
					}
					return m, tea.Quit
				}
			}
		}
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		cmds = append(cmds, cmd)
		m.updateDetails()
		return m, tea.Batch(cmds...)
	}

	return m, tea.Batch(cmds...)
}

func (m *findModel) rebuildLayout() {
	w := m.width
	if w <= 0 {
		w = 100
	}
	h := m.height
	if h <= 0 {
		h = 30
	}

	splitDetails := w >= 110
	tableWidth := w
	detailsWidth := 0
	if splitDetails {
		detailsWidth = 42
		tableWidth = w - detailsWidth - 2
	}
	if tableWidth < 40 {
		tableWidth = 40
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
		{Title: "#", Width: 3},
		{Title: "Model", Width: tableFit(tableWidth, 0.30, 18)},
		{Title: "Ollama", Width: tableFit(tableWidth, 0.22, 16)},
		{Title: "Quant", Width: 6},
		{Title: "Fit", Width: 10},
		{Title: "Installed", Width: 9},
		{Title: "Score", Width: 6},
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

	m.details = viewport.New(detailsWidth, tableHeight)

	m.rebuildRows()
	m.updateDetails()
}

func tableFit(total int, frac float64, min int) int {
	v := int(float64(total) * frac)
	if v < min {
		return min
	}
	return v
}

func (m *findModel) rebuildRows() {
	rows := make([]table.Row, 0, len(m.filtered))
	for _, r := range m.filtered {
		rows = append(rows, table.Row{
			strconv.Itoa(r.Rank),
			r.ModelID,
			r.OllamaName,
			r.QuantTier,
			fitLabel(r, m.theme),
			installedLabel(r, m.theme),
			fmt.Sprintf("%.2f", r.Score),
		})
	}
	m.table.SetRows(rows)
}

func (m *findModel) updateDetails() {
	if len(m.filtered) == 0 {
		m.details.SetContent(m.theme.Muted.Render("No models match the current filter."))
		return
	}
	idx := m.table.Cursor()
	if idx < 0 || idx >= len(m.filtered) {
		return
	}
	r := m.filtered[idx]
	var b strings.Builder
	title := r.ModelID
	if m.theme.Color {
		title = m.theme.Title.Render(title)
	}
	b.WriteString(title)
	b.WriteString("\n")
	if r.Family != "" {
		b.WriteString(m.theme.Muted.Render("family: "+r.Family) + "\n")
	}
	if r.ParamsB > 0 {
		b.WriteString(m.theme.Muted.Render(fmt.Sprintf("params: %.1fB", r.ParamsB)) + "\n")
	}
	if r.Context > 0 {
		b.WriteString(m.theme.Muted.Render(fmt.Sprintf("context: %d", r.Context)) + "\n")
	}
	if len(r.Tasks) > 0 {
		b.WriteString(m.theme.Muted.Render("tasks: "+strings.Join(r.Tasks, ", ")) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(fitDetail(r, m.theme))
	b.WriteString("\n\n")
	if r.OllamaName != "" {
		hint := fmt.Sprintf("enter: install %s", r.OllamaName)
		if m.theme.Color {
			hint = m.theme.Accent.Render(hint)
		}
		b.WriteString(hint)
	}
	m.details.SetContent(b.String())
}

func (m *findModel) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if q == "" {
		m.filtered = append([]FindRow(nil), m.rows...)
		return
	}
	out := m.filtered[:0]
	for _, r := range m.rows {
		if strings.Contains(strings.ToLower(r.ModelID), q) ||
			strings.Contains(strings.ToLower(r.OllamaName), q) ||
			strings.Contains(strings.ToLower(r.Family), q) {
			out = append(out, r)
		}
	}
	m.filtered = append([]FindRow(nil), out...)
}

func (m findModel) View() string {
	if m.err != nil {
		return m.theme.Bad.Render("error: "+m.err.Error()) + "\n"
	}

	var header strings.Builder
	if m.showFull {
		header.WriteString(Banner(m.theme))
		header.WriteString("\n")
		tagLine := "find · " + taskLabel(m.task)
		if m.theme.Color {
			tagLine = m.theme.Subtitle.Render(tagLine)
		}
		header.WriteString(tagLine)
		header.WriteString("\n")
	} else {
		line := BannerCompact(m.theme) + "  " + m.theme.Muted.Render(taskLabel(m.task))
		header.WriteString(line)
		header.WriteString("\n")
	}
	header.WriteString(m.filter.View())
	header.WriteString("\n")

	if m.loading {
		return header.String() + m.spinner.View() + " loading catalog + Ollama tags…"
	}

	body := m.table.View()
	if m.details.Width > 0 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.table.View(), "  ", m.details.View())
	}

	status := ""
	if m.statusMsg != "" {
		status = m.theme.Footer.Render(m.statusMsg) + "\n"
	}

	return header.String() + "\n" + body + "\n" + status + m.help.View(m.keys)
}

func taskLabel(t string) string {
	if t == "" {
		return "all tasks"
	}
	return "task: " + t
}

func fitLabel(r FindRow, th Theme) string {
	switch {
	case r.FitsGPU:
		return th.Good.Render("GPU")
	case r.CPUOnly:
		return th.Warn.Render("CPU")
	default:
		return th.Bad.Render("too big")
	}
}

func installedLabel(r FindRow, th Theme) string {
	if r.Installed {
		return th.Good.Render("●")
	}
	return th.Muted.Render("○")
}

func fitDetail(r FindRow, th Theme) string {
	switch {
	case r.FitsGPU:
		return th.Good.Render("✓ fits in GPU VRAM")
	case r.CPUOnly:
		return th.Warn.Render("⚠ GPU too small — CPU-only viable")
	default:
		return th.Bad.Render("✗ does not fit this machine")
	}
}

// RenderFindStatic renders the find results as a static styled table.
func RenderFindStatic(theme Theme, task string, rows []FindRow, tagsErr error) string {
	var b strings.Builder
	b.WriteString(Banner(theme))
	b.WriteString("\n\n")
	if task == "" {
		b.WriteString(theme.Muted.Render("task filter: (all models)"))
	} else {
		b.WriteString(theme.Muted.Render("task filter: " + task))
	}
	b.WriteString("\n")
	if tagsErr != nil {
		b.WriteString(theme.Bad.Render("Ollama /api/tags unavailable: " + tagsErr.Error()))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	tableRows := make([][]string, 0, len(rows))
	for _, r := range rows {
		tableRows = append(tableRows, []string{
			strconv.Itoa(r.Rank),
			r.ModelID,
			r.OllamaName,
			r.QuantTier,
			fitLabel(r, theme),
			installedLabel(r, theme),
			fmt.Sprintf("%.3f", r.Score),
		})
	}
	t := Table{
		Headers: []string{"#", "Model", "Ollama", "Quant", "Fit", "Inst", "Score"},
		Rows:    tableRows,
		Aligns:  []Align{AlignRight, AlignLeft, AlignLeft, AlignLeft, AlignLeft, AlignCenter, AlignRight},
	}
	b.WriteString(t.Render(theme))
	return b.String()
}
