package theme

import "github.com/charmbracelet/lipgloss"

var TokyoNight = Palette{
	Name:       "tokyonight",
	Background: lipgloss.Color("#1a1b26"),
	Foreground: lipgloss.Color("#c0caf5"),
	Muted:      lipgloss.Color("#565f89"),
	Accent:     lipgloss.Color("#7aa2f7"),
	Success:    lipgloss.Color("#9ece6a"),
	Warning:    lipgloss.Color("#e0af68"),
	Error:      lipgloss.Color("#f7768e"),
	Border:     lipgloss.Color("#292e42"),
}
