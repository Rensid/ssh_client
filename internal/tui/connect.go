package tui

import (
	"fmt"
	"os/user"
	"strings"
	"time"

	"sshterm/internal/ssh"
	"sshterm/internal/term"
	"sshterm/internal/theme"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	vt10x "github.com/hinshun/vt10x"
)

const (
	fieldHost = iota
	fieldPort
	fieldUser
	fieldPassword
	fieldCount
)

type connectResultMsg struct {
	transport *ssh.Transport
	engine    *term.Engine
	host      string
	err       error
}

type sshDoneMsg struct {
	err error
}

func initConnectInputs() []textinput.Model {
	inputs := make([]textinput.Model, fieldCount)

	inputs[fieldHost] = textinput.New()
	inputs[fieldHost].Prompt = ""
	inputs[fieldHost].Placeholder = "192.168.1.1"
	inputs[fieldHost].Focus()
	inputs[fieldHost].Width = 30

	inputs[fieldPort] = textinput.New()
	inputs[fieldPort].Prompt = ""
	inputs[fieldPort].Placeholder = "22"
	inputs[fieldPort].SetValue("22")
	inputs[fieldPort].CharLimit = 5
	inputs[fieldPort].Width = 30

	inputs[fieldUser] = textinput.New()
	inputs[fieldUser].Prompt = ""
	inputs[fieldUser].Placeholder = "root"
	if u, err := user.Current(); err == nil {
		inputs[fieldUser].SetValue(u.Username)
	}
	inputs[fieldUser].Width = 30

	inputs[fieldPassword] = textinput.New()
	inputs[fieldPassword].Prompt = ""
	inputs[fieldPassword].Placeholder = "leave empty for SSH keys"
	inputs[fieldPassword].EchoMode = textinput.EchoPassword
	inputs[fieldPassword].EchoCharacter = '•'
	inputs[fieldPassword].Width = 30

	return inputs
}

func (m Model) updateConnect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = ScreenMain
		m.connectErr = nil
		return m, nil

	case "tab":
		m.connectInputs[m.connectFocus].Blur()
		m.connectFocus = (m.connectFocus + 1) % fieldCount
		cmd := m.connectInputs[m.connectFocus].Focus()
		return m, cmd

	case "shift+tab":
		m.connectInputs[m.connectFocus].Blur()
		m.connectFocus = (m.connectFocus - 1 + fieldCount) % fieldCount
		cmd := m.connectInputs[m.connectFocus].Focus()
		return m, cmd

	case "enter":
		if m.connecting {
			return m, nil
		}

		host := m.connectInputs[fieldHost].Value()
		port := m.connectInputs[fieldPort].Value()
		user := m.connectInputs[fieldUser].Value()
		pass := m.connectInputs[fieldPassword].Value()

		if host == "" {
			m.connectErr = fmt.Errorf("host is required")
			return m, nil
		}
		if port == "" {
			port = "22"
		}
		if user == "" {
			user = "root"
		}

		m.connecting = true
		m.connectErr = nil
		return m, doConnect(host, port, user, pass)
	}

	var cmd tea.Cmd
	m.connectInputs[m.connectFocus], cmd = m.connectInputs[m.connectFocus].Update(msg)
	return m, cmd
}

func doConnect(host, port, user, password string) tea.Cmd {
	return func() tea.Msg {
		transport, err := ssh.Connect(host, port, user, password)
		if err != nil {
			return connectResultMsg{err: err}
		}
		engine := term.NewEngine(80, 24)
		return connectResultMsg{
			transport: transport,
			engine:    engine,
			host:      user + "@" + host,
		}
	}
}

func startReadingCmd(transport *ssh.Transport, engine *term.Engine) tea.Cmd {
	return func() tea.Msg {
		br := transport.NewReader()
		for {
			err := engine.Parse(br)
			if err != nil {
				transport.Close()
				return sshDoneMsg{err: err}
			}
		}
	}
}

func (m Model) renderConnect(p theme.Palette) string {
	w := m.width
	contentHeight := m.height - 3
	if contentHeight < 1 {
		contentHeight = 1
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(p.Accent).
		Bold(true)

	dimStyle := lipgloss.NewStyle().
		Foreground(p.Muted)

	errorStyle := lipgloss.NewStyle().
		Foreground(p.Error)

	labelStyle := lipgloss.NewStyle().
		Foreground(p.Foreground).
		Width(10)

	labelFocusedStyle := lipgloss.NewStyle().
		Foreground(p.Accent).
		Width(10).
		Bold(true)

	labels := []string{"Host", "Port", "User", "Password"}

	lines := make([]string, 0, contentHeight)
	lines = append(lines, "")
	lines = append(lines, titleStyle.Render("  Connect to Host"))
	lines = append(lines, dimStyle.Render("  "+strings.Repeat("─", 20)))
	lines = append(lines, "")

	for i, label := range labels {
		focused := i == m.connectFocus

		ls := labelStyle
		cursor := "  "
		if focused {
			ls = labelFocusedStyle
			cursor = "▸ "
		}

		input := m.connectInputs[i]
		if focused {
			input.TextStyle = lipgloss.NewStyle().Foreground(p.Foreground)
			input.PlaceholderStyle = lipgloss.NewStyle().Foreground(p.Muted)
		} else {
			input.TextStyle = lipgloss.NewStyle().Foreground(p.Muted)
			input.PlaceholderStyle = lipgloss.NewStyle().Foreground(p.Border)
		}

		lines = append(lines, cursor+ls.Render(label)+input.View())
	}

	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("  Leave password empty to use SSH keys (~/.ssh/)"))

	if m.connectErr != nil {
		lines = append(lines, "")
		lines = append(lines, errorStyle.Render("  ✗ "+m.connectErr.Error()))
	}

	if m.connecting {
		lines = append(lines, "")
		lines = append(lines, "  "+m.spinner.View()+dimStyle.Render(" Connecting..."))
	}

	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("  Tab next · Shift+Tab prev · Enter connect · Esc cancel"))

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

func (m Model) renderTerminal(p theme.Palette) string {
	if m.engine == nil {
		return ""
	}

	snap := m.engine.Snapshot()

	cursorVisible := snap.Cursor.Visible &&
		snap.Cursor.Y >= 0 && snap.Cursor.Y < snap.Rows && snap.Cursor.Y < m.terminalHeight() &&
		snap.Cursor.X >= 0 && snap.Cursor.X < snap.Cols && snap.Cursor.X < m.width

	var b strings.Builder
	for y := 0; y < snap.Rows && y < m.terminalHeight(); y++ {
		for x := 0; x < snap.Cols && x < m.width; x++ {
			cell := snap.Cells[y][x]
			style := lipgloss.NewStyle()

			fg := colorToLipgloss(cell.FG, true)
			bg := colorToLipgloss(cell.BG, false)

			if fg != "" {
				style = style.Foreground(lipgloss.Color(fg))
			}
			if bg != "" {
				style = style.Background(lipgloss.Color(bg))
			}
			if cell.Bold {
				style = style.Bold(true)
			}

			if cursorVisible && x == snap.Cursor.X && y == snap.Cursor.Y {
				style = style.Reverse(true)
			}

			char := cell.Char
			if char == 0 || char == ' ' {
				b.WriteString(style.Render(" "))
			} else {
				b.WriteString(style.Render(string(char)))
			}
		}
		if y < snap.Rows-1 {
			b.WriteByte('\n')
		}
	}

	return b.String()
}

func (m Model) terminalHeight() int {
	h := m.height - 3
	if h < 1 {
		h = 1
	}
	return h
}

func colorToLipgloss(c vt10x.Color, isFg bool) string {
	const defaultFg = "#c0c0c0"
	const defaultBg = "#1a1b26"

	switch {
	case c >= 0 && c < 16:
		ansiColors := [16]string{
			"#000000", "#cd0000", "#00cd00", "#cdcd00",
			"#0000ee", "#cd00cd", "#00cdcd", "#e5e5e5",
			"#7f7f7f", "#ff0000", "#00ff00", "#ffff00",
			"#5c5cff", "#ff00ff", "#00ffff", "#ffffff",
		}
		if int(c) < len(ansiColors) {
			return ansiColors[c]
		}
	case c >= 16 && c < 256:
		return fmt.Sprintf("%d", c)
	case uint32(c) >= 1<<24:
		if isFg {
			return defaultFg
		}
		return defaultBg
	default:
		r := (uint32(c) >> 16) & 0xff
		g := (uint32(c) >> 8) & 0xff
		b := uint32(c) & 0xff
		if r == 0 && g == 0 && b == 0 {
			if isFg {
				return defaultFg
			}
			return defaultBg
		}
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return ""
}

type tickScreenMsg time.Time

func tickScreen() tea.Cmd {
	return tea.Tick(33*time.Millisecond, func(t time.Time) tea.Msg {
		return tickScreenMsg(t)
	})
}
