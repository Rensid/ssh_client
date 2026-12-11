package tui

import (
	"fmt"
	"strings"
	"time"

	"sshterm/internal/ssh"
	"sshterm/internal/term"
	"sshterm/internal/theme"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Screen int

const (
	ScreenMain Screen = iota
	ScreenThemes
	ScreenConnect
	ScreenHosts
	ScreenTerminal
)

type tickMsg time.Time

type Model struct {
	width   int
	height  int
	screen  Screen
	spinner spinner.Model

	themeCursor int

	transport *ssh.Transport

	engine *term.Engine

	lastHost   string
	connecting bool
	connectErr error

	connectInputs []textinput.Model
	connectFocus  int

	hosts             []ssh.HostEntry
	hostsCursor       int
	hostsScrollOffset int
	hostsFilter       string
	hostsErr          error
}

func New() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(theme.Current.Accent)

	cursor := 0
	for i, t := range theme.All {
		if t.Name == theme.Current.Name {
			cursor = i
			break
		}
	}

	return Model{
		spinner:       s,
		themeCursor:   cursor,
		connectInputs: initConnectInputs(),
		lastHost:      "no host",
	}
}

func (m Model) effectivePalette() theme.Palette {
	if m.screen == ScreenThemes && m.themeCursor < len(theme.All) {
		return theme.All[m.themeCursor]
	}
	return theme.Current
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, tickEvery())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var spinnerCmd tea.Cmd
	m.spinner, spinnerCmd = m.spinner.Update(msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.engine != nil && m.screen == ScreenTerminal {
			cols := m.width
			rows := m.terminalHeight()
			m.engine.Resize(cols, rows)
			if m.transport != nil {
				m.transport.Resize(rows, cols)
			}
		}
		return m, spinnerCmd

	case tea.KeyMsg:
		if m.screen == ScreenTerminal && m.transport != nil {
			return m, m.forwardKey(msg)
		}

		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}

		var cmd tea.Cmd
		switch m.screen {
		case ScreenMain:
			m, cmd = m.updateMain(msg)
		case ScreenThemes:
			m, cmd = m.updateThemes(msg)
		case ScreenConnect:
			var model tea.Model
			model, cmd = m.updateConnect(msg)
			m = model.(Model)
		case ScreenHosts:
			m, cmd = m.updateHosts(msg)
		}
		return m, tea.Batch(cmd, spinnerCmd)

	case connectResultMsg:
		m.connecting = false
		if msg.err != nil {
			m.connectErr = msg.err
			return m, spinnerCmd
		}
		m.transport = msg.transport
		m.engine = msg.engine
		m.lastHost = msg.host
		m.screen = ScreenTerminal

		cols := m.width
		rows := m.terminalHeight()
		m.engine.Resize(cols, rows)
		m.transport.Resize(rows, cols)

		return m, tea.Batch(
			startReadingCmd(m.transport, m.engine),
			tickScreen(),
		)

	case hostConnectMsg:
		m.connecting = false
		if msg.err != nil {
			m.connectErr = msg.err
			return m, spinnerCmd
		}
		m.transport = msg.transport
		m.engine = msg.engine
		m.lastHost = msg.host
		m.screen = ScreenTerminal

		cols := m.width
		rows := m.terminalHeight()
		m.engine.Resize(cols, rows)
		m.transport.Resize(rows, cols)

		return m, tea.Batch(
			startReadingCmd(m.transport, m.engine),
			tickScreen(),
		)

	case hostsLoadedMsg:
		if msg.err != nil {
			m.hostsErr = msg.err
		} else {
			m.hosts = msg.hosts
		}
		return m, spinnerCmd

	case sshDoneMsg:
		m.screen = ScreenMain
		if msg.err != nil {
			m.connectErr = msg.err
		} else {
			m.connectErr = nil
		}
		m.transport = nil
		m.engine = nil
		return m, spinnerCmd

	case tickScreenMsg:
		if m.screen == ScreenTerminal {
			return m, tea.Batch(tickScreen(), spinnerCmd)
		}
		return m, spinnerCmd

	case tickMsg:
		return m, tea.Batch(tickEvery(), spinnerCmd)
	}

	if m.screen == ScreenConnect && len(m.connectInputs) > 0 {
		var inputCmd tea.Cmd
		m.connectInputs[m.connectFocus], inputCmd = m.connectInputs[m.connectFocus].Update(msg)
		return m, tea.Batch(inputCmd, spinnerCmd)
	}

	return m, spinnerCmd
}

func (m Model) forwardKey(msg tea.KeyMsg) tea.Cmd {
	data := keyToBytes(msg)
	if len(data) == 0 {
		return nil
	}
	if m.transport != nil {
		m.transport.Write(data)
	}
	return nil
}

func (m Model) updateMain(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "t":
		m.screen = ScreenThemes
		for i, t := range theme.All {
			if t.Name == theme.Current.Name {
				m.themeCursor = i
				break
			}
		}
	case "c":
		m.screen = ScreenHosts
		m.hostsCursor = 0
		m.hostsScrollOffset = 0
		m.hostsFilter = ""
		m.connectErr = nil
		m.connecting = false
		if m.hosts == nil {
			return m, func() tea.Msg { return loadHostsCmd() }
		}
		return m, nil
	}
	return m, nil
}

func (m Model) updateThemes(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "t":
		m.screen = ScreenMain
	case "up", "k":
		if m.themeCursor > 0 {
			m.themeCursor--
		}
	case "down", "j":
		if m.themeCursor < len(theme.All)-1 {
			m.themeCursor++
		}
	case "enter":
		theme.Current = theme.All[m.themeCursor]
		m.spinner.Style = lipgloss.NewStyle().Foreground(theme.Current.Accent)
		m.screen = ScreenMain
	}
	return m, nil
}

func (m Model) View() string {
	if m.width < 40 || m.height < 8 {
		return fmt.Sprintf("\n  sshterm — terminal too small (%dx%d)", m.width, m.height)
	}

	p := m.effectivePalette()

	var content string
	switch m.screen {
	case ScreenMain:
		content = m.renderMainContent(p)
	case ScreenThemes:
		content = m.renderThemePicker(p)
	case ScreenConnect:
		content = m.renderConnect(p)
	case ScreenTerminal:
		content = m.renderTerminal(p)
	case ScreenHosts:
		content = m.renderHosts(p)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		m.renderHeader(p),
		content,
		m.renderStatusBar(p),
	)
}

func (m Model) renderHeader(p theme.Palette) string {
	w := m.width

	appNameStyle := lipgloss.NewStyle().
		Background(p.Background).
		Foreground(p.Accent).
		Bold(true).
		Padding(0, 1)

	taglineStyle := lipgloss.NewStyle().
		Background(p.Background).
		Foreground(p.Muted)

	clockStyle := lipgloss.NewStyle().
		Background(p.Background).
		Foreground(p.Foreground).
		Padding(0, 1)

	appName := appNameStyle.Render("sshterm")
	tagline := taglineStyle.Render("enhanced ssh terminal")
	clock := clockStyle.Render(time.Now().Format("15:04:05"))

	content := appName + " " + tagline
	padLen := w - lipgloss.Width(content) - lipgloss.Width(clock)
	if padLen < 1 {
		padLen = 1
	}
	padding := lipgloss.NewStyle().
		Background(p.Background).
		Render(strings.Repeat(" ", padLen))

	header := content + padding + clock

	borderLine := lipgloss.NewStyle().
		Foreground(p.Border).
		Render(strings.Repeat("─", w))

	return lipgloss.NewStyle().
		Background(p.Background).
		Render(header + "\n" + borderLine)
}

func (m Model) renderMainContent(p theme.Palette) string {
	w := m.width
	contentHeight := m.height - 3
	if contentHeight < 1 {
		contentHeight = 1
	}

	dimStyle := lipgloss.NewStyle().
		Foreground(p.Muted)

	lines := make([]string, 0, contentHeight)

	if m.connectErr != nil && m.transport == nil {
		errorStyle := lipgloss.NewStyle().Foreground(p.Error)
		lines = append(lines, "")
		lines = append(lines, errorStyle.Render("  ✗ "+m.connectErr.Error()))
		lines = append(lines, "")
		lines = append(lines, dimStyle.Render("  c connect · t themes · q quit"))
	} else if m.lastHost != "no host" && m.transport == nil {
		accentStyle := lipgloss.NewStyle().Foreground(p.Accent).Bold(true)
		lines = append(lines, "")
		lines = append(lines, "  "+accentStyle.Render("Session ended: ")+m.lastHost)
		lines = append(lines, "")
		lines = append(lines, dimStyle.Render("  c connect · t themes · q quit"))
	} else {
		lines = append(lines, "")
		lines = append(lines, centerText(w, dimStyle, "No host connected"))
		lines = append(lines, "")
		lines = append(lines, centerText(w, dimStyle, "Connect to an SSH host to get started"))
		lines = append(lines, "")
		lines = append(lines, centerText(w, dimStyle, "c connect · t themes · q quit"))
	}

	for len(lines) < contentHeight {
		lines = append(lines, "")
	}
	if len(lines) > contentHeight {
		lines = lines[:contentHeight]
	}

	return lipgloss.NewStyle().
		Background(p.Background).
		Width(w).
		Render(strings.Join(lines, "\n"))
}

func (m Model) renderThemePicker(p theme.Palette) string {
	w := m.width
	contentHeight := m.height - 3
	if contentHeight < 1 {
		contentHeight = 1
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(p.Accent).
		Bold(true)

	itemStyle := lipgloss.NewStyle().
		Foreground(p.Foreground)

	cursorStyle := lipgloss.NewStyle().
		Foreground(p.Background).
		Background(p.Accent).
		Bold(true)

	activeMarkStyle := lipgloss.NewStyle().
		Foreground(p.Success)

	dimStyle := lipgloss.NewStyle().
		Foreground(p.Muted)

	lines := make([]string, 0, contentHeight)
	lines = append(lines, "")
	lines = append(lines, titleStyle.Render("  Select Theme"))
	lines = append(lines, dimStyle.Render("  "+strings.Repeat("─", 20)))
	lines = append(lines, "")

	for i, t := range theme.All {
		prefix := "  "
		style := itemStyle
		if i == m.themeCursor {
			prefix = "▸ "
			style = cursorStyle
		}

		line := style.Render(prefix + t.Name)

		if t.Name == theme.Current.Name {
			line += " " + activeMarkStyle.Render("(active)")
		}
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("  ↑/k ↓/j navigate · enter select · esc cancel"))

	for len(lines) < contentHeight {
		lines = append(lines, "")
	}
	if len(lines) > contentHeight {
		lines = lines[:contentHeight]
	}

	return lipgloss.NewStyle().
		Background(p.Background).
		Width(w).
		Render(strings.Join(lines, "\n"))
}

func (m Model) renderStatusBar(p theme.Palette) string {
	w := m.width

	statusBg := lipgloss.NewStyle().Background(p.Border)

	statusStyle := lipgloss.NewStyle().
		Background(p.Border).
		Foreground(p.Foreground).
		Padding(0, 1)

	dimStatusStyle := lipgloss.NewStyle().
		Background(p.Border).
		Foreground(p.Muted).
		Padding(0, 1)

	var connIndicator string
	if m.screen == ScreenTerminal {
		connIndicator = lipgloss.NewStyle().
			Background(p.Border).
			Foreground(p.Success).
			Bold(true).
			Padding(0, 1).
			Render("● CONNECTED")
	} else if m.lastHost != "no host" && m.transport == nil {
		connIndicator = lipgloss.NewStyle().
			Background(p.Border).
			Foreground(p.Muted).
			Padding(0, 1).
			Render("● IDLE")
	} else {
		connIndicator = lipgloss.NewStyle().
			Background(p.Border).
			Foreground(p.Muted).
			Padding(0, 1).
			Render("● OFFLINE")
	}

	hostInfo := statusStyle.Render(m.lastHost)
	themeName := p.Name
	spinAndTheme := dimStatusStyle.Render(m.spinner.View() + " " + themeName + " ")

	left := connIndicator + hostInfo
	right := spinAndTheme

	padLen := w - lipgloss.Width(left) - lipgloss.Width(right)
	if padLen < 0 {
		padLen = 0
	}
	padding := statusBg.Render(strings.Repeat(" ", padLen))

	return statusBg.Render(left + padding + right)
}

func tickEvery() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func centerText(width int, style lipgloss.Style, text string) string {
	pad := max(0, (width-lipgloss.Width(style.Render(text)))/2)
	return style.Render(strings.Repeat(" ", pad) + text)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
