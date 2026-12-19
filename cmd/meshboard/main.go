package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/liam/meshboard/internal/cluster"
	"github.com/liam/meshboard/internal/tui"
)

func main() {
	dataDir := flag.String("data-dir", ".meshboard", "Directory for local CRDT snapshots")
	flag.Parse()

	c := cluster.NewDemoCluster()
	m := tui.NewModel(c, *dataDir)

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "meshboard: %v\n", err)
		os.Exit(1)
	}
}
