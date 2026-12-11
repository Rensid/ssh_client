package theme

import "github.com/charmbracelet/lipgloss"

var Matrix = Palette{
	Name:       "matrix",
	Background: lipgloss.Color("#0a0a0a"),
	Foreground: lipgloss.Color("#00ff41"),
	Muted:      lipgloss.Color("#005f15"),
	Accent:     lipgloss.Color("#39ff14"),
	Success:    lipgloss.Color("#00ff41"),
	Warning:    lipgloss.Color("#b5ff4d"),
	Error:      lipgloss.Color("#ff3333"),
	Border:     lipgloss.Color("#003d00"),
}
