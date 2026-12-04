package terminal

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type chooserModel struct {
	cursor   int
	selected int
}

func initialChooser() chooserModel {
	return chooserModel{
		cursor:   0,
		selected: 0,
	}
}

func (m chooserModel) Init() tea.Cmd {
	return nil
}

func (m chooserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < 1 {
				m.cursor++
			}

		case "enter":
			m.selected = m.cursor + 1
			return m, tea.Quit

		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m chooserModel) View() tea.View {
	parts := []string{"PART 1", "PART 2"}

	var items []string

	for i, part := range parts {
		if m.cursor == i {
			items = append(items, selectedStyle.Render("❄ "+part))
		} else {
			items = append(items, normalStyle.Render("  "+part))
		}
	}

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		subtitleStyle.Render("SELECT PART"),
		"",
		lipgloss.JoinVertical(lipgloss.Left, items...),
		"",
		helpStyle.Render("↑/↓ Navigate • Enter Select • Q Quit"),
	)

	return tea.NewView(content)
}

func ChoosePart() (int, error) {
	p := tea.NewProgram(initialChooser())

	model, err := p.Run()
	if err != nil {
		return 0, err
	}

	result := model.(chooserModel)

	if result.selected == 0 {
		return 0, fmt.Errorf("no puzzle part selected")
	}

	return result.selected, nil
}
