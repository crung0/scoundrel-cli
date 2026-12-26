package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"scoundrel-cli/internal/highscore"
)

func main() {
	m := initialModel()
	if path, err := highscore.DefaultPath(); err == nil {
		m.scores = highscore.New(path)
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
