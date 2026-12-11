package tui

import (
	"strings"

	"sshterm/internal/ssh"
	"sshterm/internal/term"
	"sshterm/internal/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type hostsLoadedMsg struct {
	hosts []ssh.HostEntry
	err   error
}

type hostConnectMsg struct {
	transport *ssh.Transport
	engine    *term.Engine
	host      string
	err       error
}

func loadHostsCmd() tea.Msg {
	hosts, err := ssh.ParseConfig()
	return hostsLoadedMsg{hosts: hosts, err: err}
}

func connectHostCmd(entry ssh.HostEntry) tea.Cmd {
	return func() tea.Msg {
		transport, err := ssh.ConnectEntry(entry)
		if err != nil {
			return hostConnectMsg{err: err}
		}
		engine := term.NewEngine(80, 24)
		addr := entry.User
		if addr == "" {
			addr = "root"
		}
		addr += "@" + entry.HostName
		if entry.Port != "" && entry.Port != "22" {
			addr += ":" + entry.Port
		}
		return hostConnectMsg{
			transport: transport,
			engine:    engine,
			host:      addr,
		}
	}
}

func (m Model) updateHosts(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = ScreenMain
		m.hostsFilter = ""
		return m, nil

	case "m":
		m.screen = ScreenConnect
		m.connectErr = nil
		m.connecting = false
		m.connectFocus = 0
		for i := range m.connectInputs {
			m.connectInputs[i].Blur()
		}
		m.connectInputs[0].Focus()
		return m, nil

	case "backspace":
		if len(m.hostsFilter) > 0 {
			m.hostsFilter = m.hostsFilter[:len(m.hostsFilter)-1]
			m.hostsCursor = 0
			m.hostsScrollOffset = 0
		}
		return m, nil

	case "enter":
		filtered := m.filteredHosts()
		if len(filtered) > 0 && m.hostsCursor < len(filtered) {
			entry := filtered[m.hostsCursor]
			m.connecting = true
			m.connectErr = nil
			return m, connectHostCmd(entry)
		}
		return m, nil

	case "up", "k":
		if m.hostsCursor > 0 {
			m.hostsCursor--
		}
		m.recalcHostsScroll()
		return m, nil

	case "down", "j":
		filtered := m.filteredHosts()
		if m.hostsCursor < len(filtered)-1 {
			m.hostsCursor++
		}
		m.recalcHostsScroll()
		return m, nil
	}

	if len(msg.Runes) > 0 {
		for _, r := range msg.Runes {
			if r >= 32 && r < 127 {
				m.hostsFilter += string(r)
				m.hostsCursor = 0
				m.hostsScrollOffset = 0
			}
		}
	}

	return m, nil
}

func (m Model) filteredHosts() []ssh.HostEntry {
	if m.hostsFilter == "" {
		return m.hosts
	}
	filter := strings.ToLower(m.hostsFilter)
	var result []ssh.HostEntry
	for _, h := range m.hosts {
		if strings.Contains(strings.ToLower(h.Alias), filter) ||
			strings.Contains(strings.ToLower(h.HostName), filter) {
			result = append(result, h)
		}
	}
	return result
}

func (m Model) renderHosts(p theme.Palette) string {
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

	dimStyle := lipgloss.NewStyle().
		Foreground(p.Muted)

	accentStyle := lipgloss.NewStyle().
		Foreground(p.Accent)

	errorStyle := lipgloss.NewStyle().
		Foreground(p.Error)

	filterStyle := lipgloss.NewStyle().
		Foreground(p.Foreground).
		Bold(true)

	lines := make([]string, 0, contentHeight)
	lines = append(lines, "")
	lines = append(lines, titleStyle.Render("  SSH Hosts"))

	if m.hostsFilter != "" {
		lines = append(lines, dimStyle.Render("  "+strings.Repeat("─", 20)))
		lines = append(lines, "  filter: "+filterStyle.Render(m.hostsFilter))
	} else {
		lines = append(lines, dimStyle.Render("  "+strings.Repeat("─", 20)))
		lines = append(lines, dimStyle.Render("  type to filter..."))
	}
	lines = append(lines, "")

	filtered := m.filteredHosts()

	if len(filtered) == 0 {
		if len(m.hosts) == 0 && m.hostsErr != nil {
			lines = append(lines, errorStyle.Render("  ✗ "+m.hostsErr.Error()))
		} else if m.hostsFilter != "" {
			lines = append(lines, dimStyle.Render("  no matching hosts"))
		} else {
			lines = append(lines, dimStyle.Render("  no hosts found in ~/.ssh/config"))
		}
	} else {
		maxVisible := contentHeight - 8
		if maxVisible < 1 {
			maxVisible = 1
		}
		if maxVisible > len(filtered) {
			maxVisible = len(filtered)
		}

		if m.hostsCursor >= len(filtered) {
			m.hostsCursor = len(filtered) - 1
		}

		scrollOffset := m.hostsScrollOffset
		if scrollOffset+maxVisible > len(filtered) {
			scrollOffset = len(filtered) - maxVisible
		}
		if scrollOffset < 0 {
			scrollOffset = 0
		}

		visible := filtered[scrollOffset : scrollOffset+maxVisible]

		for i, h := range visible {
			idx := i + scrollOffset
			prefix := "  "
			style := itemStyle
			if idx == m.hostsCursor {
				prefix = "▸ "
				style = cursorStyle
			}

			name := style.Render(prefix + h.Alias)
			info := dimStyle.Render("  " + h.HostName)
			if h.User != "" {
				info += dimStyle.Render("  " + h.User)
			}
			if h.Port != "" && h.Port != "22" {
				info += accentStyle.Render("  :" + h.Port)
			}

			lines = append(lines, name+info)
		}

	}

	if m.connectErr != nil {
		lines = append(lines, "")
		lines = append(lines, errorStyle.Render("  ✗ "+m.connectErr.Error()))
	}

	if m.connecting {
		lines = append(lines, "")
		lines = append(lines, "  "+m.spinner.View()+dimStyle.Render(" Connecting..."))
	}

	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("  ↑/k ↓/j navigate · enter connect · m manual · esc back"))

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

func (m *Model) recalcHostsScroll() {
	filtered := m.filteredHosts()
	contentHeight := m.height - 3
	if contentHeight < 1 {
		contentHeight = 1
	}
	maxVisible := contentHeight - 8
	if maxVisible < 1 {
		maxVisible = 1
	}
	if maxVisible > len(filtered) {
		maxVisible = len(filtered)
	}
	if len(filtered) <= maxVisible {
		m.hostsScrollOffset = 0
		return
	}
	if m.hostsCursor > m.hostsScrollOffset+maxVisible-1 {
		m.hostsScrollOffset = m.hostsCursor - maxVisible + 1
	} else if m.hostsCursor < m.hostsScrollOffset {
		m.hostsScrollOffset = m.hostsCursor
	}
	if m.hostsScrollOffset > len(filtered)-maxVisible {
		m.hostsScrollOffset = len(filtered) - maxVisible
	}
	if m.hostsScrollOffset < 0 {
		m.hostsScrollOffset = 0
	}
}
