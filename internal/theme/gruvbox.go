package theme

import "github.com/charmbracelet/lipgloss"

var Gruvbox = Palette{
	Name:       "gruvbox",
	Background: lipgloss.Color("#282828"),
	Foreground: lipgloss.Color("#ebdbb2"),
	Muted:      lipgloss.Color("#665c54"),
	Accent:     lipgloss.Color("#83a598"),
	Success:    lipgloss.Color("#b8bb26"),
	Warning:    lipgloss.Color("#fabd2f"),
	Error:      lipgloss.Color("#fb4934"),
	Border:     lipgloss.Color("#3c3836"),
}
