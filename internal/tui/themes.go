package tui

import "github.com/charmbracelet/lipgloss"

// Theme defines the color palette for meshboard.
type Theme struct {
	Name      string
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Accent    lipgloss.Color
	Success   lipgloss.Color
	Warning   lipgloss.Color
	Danger    lipgloss.Color
	Text      lipgloss.Color
	Muted     lipgloss.Color
	Border    lipgloss.Color
	BgPanel   lipgloss.Color
}

var Themes = []Theme{
	{
		Name:      "Tokyo Night",
		Primary:   lipgloss.Color("#7AA2F7"),
		Secondary: lipgloss.Color("#BB9AF7"),
		Accent:    lipgloss.Color("#7DCFFF"),
		Success:   lipgloss.Color("#9ECE6A"),
		Warning:   lipgloss.Color("#E0AF68"),
		Danger:    lipgloss.Color("#F7768E"),
		Text:      lipgloss.Color("#C0CAF5"),
		Muted:     lipgloss.Color("#565F89"),
		Border:    lipgloss.Color("#414868"),
		BgPanel:   lipgloss.Color("#1A1B26"),
	},
	{
		Name:      "Catppuccin Mocha",
		Primary:   lipgloss.Color("#89B4FA"),
		Secondary: lipgloss.Color("#CBA6F7"),
		Accent:    lipgloss.Color("#89DCEB"),
		Success:   lipgloss.Color("#A6E3A1"),
		Warning:   lipgloss.Color("#F9E2AF"),
		Danger:    lipgloss.Color("#F38BA8"),
		Text:      lipgloss.Color("#CDD6F4"),
		Muted:     lipgloss.Color("#6C7086"),
		Border:    lipgloss.Color("#45475A"),
		BgPanel:   lipgloss.Color("#1E1E2E"),
	},
	{
		Name:      "Gruvbox Dark",
		Primary:   lipgloss.Color("#83A598"),
		Secondary: lipgloss.Color("#D3869B"),
		Accent:    lipgloss.Color("#8EC07C"),
		Success:   lipgloss.Color("#B8BB26"),
		Warning:   lipgloss.Color("#FABD2F"),
		Danger:    lipgloss.Color("#FB4934"),
		Text:      lipgloss.Color("#EBDBB2"),
		Muted:     lipgloss.Color("#928374"),
		Border:    lipgloss.Color("#504945"),
		BgPanel:   lipgloss.Color("#282828"),
	},
	{
		Name:      "Nord",
		Primary:   lipgloss.Color("#88C0D0"),
		Secondary: lipgloss.Color("#B48EAD"),
		Accent:    lipgloss.Color("#81A1C1"),
		Success:   lipgloss.Color("#A3BE8C"),
		Warning:   lipgloss.Color("#EBCB8B"),
		Danger:    lipgloss.Color("#BF616A"),
		Text:      lipgloss.Color("#ECEFF4"),
		Muted:     lipgloss.Color("#4C566A"),
		Border:    lipgloss.Color("#434C5E"),
		BgPanel:   lipgloss.Color("#2E3440"),
	},
}
