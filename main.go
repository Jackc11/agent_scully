package main

import (
	"agent_scully/tui"
	"agent_scully/utils"
	"fmt"
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Too few arguments\n You need to enter path to config\n%s <path to config>\n", os.Args[0])
		return
	}

	configFile := os.Args[1]
	config, err := utils.ReadConfigFile(configFile)
	if err != nil {
		slog.Error("Failed to read config file", "error", err)
		return
	}
	m := tui.InitializeModel(config)
	p := tea.NewProgram(m)
	m.SetProgram(p)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "There's been an error: %v\n", err)
		os.Exit(1)
	}
}
