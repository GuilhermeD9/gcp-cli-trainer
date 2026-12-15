package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"gcp-cli-trainer/internal/progress"
	"gcp-cli-trainer/internal/tui"
)

func main() {
	store, err := progress.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao carregar progresso salvo: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(tui.NewModel(store), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao executar interface: %v\n", err)
		os.Exit(1)
	}
}
