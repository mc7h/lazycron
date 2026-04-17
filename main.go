package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lazycron/lazycron/internal/scheduler"
	"github.com/lazycron/lazycron/internal/service"
	"github.com/lazycron/lazycron/internal/ui"
)

func main() {
	providers := scheduler.DetectProviders()
	if len(providers) == 0 {
		fmt.Fprintln(os.Stderr, "No supported schedulers found (crontab, systemd, launchd)")
		os.Exit(1)
	}

	svc := service.New(providers)
	model := ui.NewAppModel(svc)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
