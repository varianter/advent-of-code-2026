package terminal

import (
	"charm.land/lipgloss/v2"
)

var (
	christmasGreen = lipgloss.Color("#165B33")
	christmasRed   = lipgloss.Color("#BB2528")
	christmasGold  = lipgloss.Color("#F8B229")
	snowWhite      = lipgloss.Color("#FFFDF5")

	// Main title
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(christmasGold).
			Background(christmasGreen).
			Padding(1, 4).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(christmasGold).
			Align(lipgloss.Center)

	// Subtitle
	subtitleStyle = lipgloss.NewStyle().
			Foreground(snowWhite).
			Italic(true).
			Align(lipgloss.Center)

	// Decorative accents
	accentStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(christmasRed)

	// Selected menu item
	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(christmasGold).
			Background(christmasGreen).
			Padding(0, 3).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(christmasGold).
			Width(24)

	// Unselected menu item
	normalStyle = lipgloss.NewStyle().
			Foreground(snowWhite).
			Padding(0, 3).
			Width(24)

	// Menu instructions
	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true)
)
