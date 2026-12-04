package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

func PrintTitle(title string, year int, day int) {
	formattedTitle := strings.ToUpper(title)
	formattedYear := strconv.Itoa(year)
	formattedDay := fmt.Sprintf("%02d", day)

	lipgloss.Println()
	lipgloss.Println(titleStyle.Render(
		fmt.Sprintf(
			"🎄 %s %s 🎄\nDAY %s", formattedTitle, formattedYear, formattedDay,
		),
	))
}

func PrintError(message string) {
	errorStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(snowWhite).
		Background(christmasRed).
		Padding(0, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(christmasRed)

	lipgloss.Println()
	lipgloss.Println(errorStyle.Render(
		fmt.Sprintf("❌ ERROR: %s", message),
	))
	lipgloss.Println()
}

func PrintSuccess(message string) {
	successStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(christmasGold).
		Background(christmasGreen).
		Padding(0, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(christmasGold)

	lipgloss.Println()
	lipgloss.Println(successStyle.Render(
		fmt.Sprintf("🎄 %s", message),
	))
	lipgloss.Println()
}
