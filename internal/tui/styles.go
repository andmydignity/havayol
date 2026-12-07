package tui

import "github.com/charmbracelet/lipgloss"

var (
	renkVurgu  = lipgloss.Color("39")
	renkSoluk  = lipgloss.Color("244")
	renkHata   = lipgloss.Color("203")
	renkBasari = lipgloss.Color("42")

	stilBaslik      = lipgloss.NewStyle().Bold(true).Foreground(renkVurgu)
	stilSecili      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(renkVurgu)
	stilSoluk       = lipgloss.NewStyle().Foreground(renkSoluk)
	stilHata        = lipgloss.NewStyle().Foreground(renkHata)
	stilBasari      = lipgloss.NewStyle().Foreground(renkBasari)
	stilTabloBaslik = lipgloss.NewStyle().Bold(true).Foreground(renkSoluk)
	stilEtiket      = lipgloss.NewStyle().Foreground(renkSoluk).Width(26)
	stilKenar       = lipgloss.NewStyle().Padding(1, 2)
)
