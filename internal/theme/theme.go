package theme

import "github.com/charmbracelet/lipgloss"

type Palette struct {
	Name       string
	Background lipgloss.Color
	Foreground lipgloss.Color
	Muted      lipgloss.Color
	Accent     lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
	Error      lipgloss.Color
	Border     lipgloss.Color
}

var All = []Palette{TokyoNight, Gruvbox, Catppuccin, Matrix, Cyberpunk}

var Current = TokyoNight

func Next() {
	for i, t := range All {
		if t.Name == Current.Name {
			Current = All[(i+1)%len(All)]
			return
		}
	}
}

func ByName(name string) Palette {
	for _, t := range All {
		if t.Name == name {
			return t
		}
	}
	return TokyoNight
}
