package tui

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type installLineMsg struct{ line string }
type installDoneMsg struct{ err error }

type installModel struct {
	theme    Theme
	spinner  spinner.Model
	progress progress.Model
	log      viewport.Model
	title    string
	lines    []string
	pct      float64
	stage    string
	done     bool
	err      error
	width    int
	height   int
}

func RunInstall(ollamaBin, name string) error {
	theme := DefaultTheme(DetectProfile(), ColorEnabled(false))
	m := installModel{
		theme:    theme,
		spinner:  NewSpinner(theme),
		progress: progress.New(progress.WithDefaultGradient()),
		log:      viewport.New(80, 10),
		title:    "ollama pull " + name,
	}

	lineCh := make(chan string, 64)
	doneCh := make(chan error, 1)

	cmd := exec.Command(ollamaBin, "pull", name)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start ollama: %w", err)
	}

	go streamPipe(stdout, lineCh)
	go streamPipe(stderr, lineCh)
	go func() {
		werr := cmd.Wait()
		close(lineCh)
		doneCh <- werr
	}()

	p := tea.NewProgram(m, tea.WithAltScreen())
	go func() {
		for line := range lineCh {
			p.Send(installLineMsg{line: line})
		}
		p.Send(installDoneMsg{err: <-doneCh})
	}()
	_, err = p.Run()
	return err
}

func streamPipe(r io.Reader, ch chan<- string) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		ch <- sc.Text()
	}
}

func (m installModel) Init() tea.Cmd {
	return m.spinner.Tick
}

var pctRE = regexp.MustCompile(`(\d+(?:\.\d+)?)%`)

func (m installModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.progress.Width = msg.Width - 4
		m.log.Width = msg.Width - 2
		m.log.Height = msg.Height - 8
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case spinner.TickMsg:
		if m.done {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case installLineMsg:
		m.lines = append(m.lines, msg.line)
		if len(m.lines) > 200 {
			m.lines = m.lines[len(m.lines)-200:]
		}
		if match := pctRE.FindStringSubmatch(msg.line); len(match) == 2 {
			if v, err := strconv.ParseFloat(match[1], 64); err == nil {
				m.pct = v / 100
			}
		}
		if strings.HasPrefix(strings.TrimSpace(msg.line), "pulling") {
			m.stage = strings.TrimSpace(msg.line)
		}
		m.log.SetContent(strings.Join(m.lines, "\n"))
		m.log.GotoBottom()
		return m, nil
	case installDoneMsg:
		m.done = true
		m.err = msg.err
		if msg.err == nil {
			m.pct = 1
		}
		return m, tea.Quit
	}
	return m, nil
}

func (m installModel) View() string {
	var b strings.Builder
	title := m.title
	if m.theme.Color {
		title = m.theme.Title.Render(title)
	}
	b.WriteString(title)
	b.WriteString("\n\n")
	if !m.done {
		b.WriteString(m.spinner.View() + " " + m.stage + "\n")
	} else if m.err != nil {
		b.WriteString(m.theme.Bad.Render("✗ failed: "+m.err.Error()) + "\n")
	} else {
		b.WriteString(m.theme.Good.Render("✓ install complete") + "\n")
	}
	b.WriteString(m.progress.ViewAs(m.pct))
	b.WriteString("\n\n")
	b.WriteString(lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Border.GetForeground()).
		Padding(0, 1).
		Render(m.log.View()))
	b.WriteString("\n")
	if m.done {
		b.WriteString(m.theme.Footer.Render("press q to exit"))
	}
	return b.String()
}
