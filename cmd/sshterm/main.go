package main

import (
	"flag"
	"fmt"
	"os"

	"sshterm/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("sshterm %s\n", version)
		os.Exit(0)
	}

	p := tea.NewProgram(
		tui.New(),
		tea.WithAltScreen(),
		tea.WithFPS(30),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "sshterm: %v\n", err)
		os.Exit(1)
	}
}
