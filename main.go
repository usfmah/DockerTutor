
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct{}

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#B38BFA"))

	subtitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A1A1AA"))

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#71717A"))
)

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// events in bubble tea arrive as events, here we ask for message type
	switch msg := msg.(type) {
	// Which key we used?
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	content := titleStyle.Render("DockerTutor") + "\n\n" +
		subtitleStyle.Render("Learn Docker. One command at a time.") + "\n\n" +
		helpStyle.Render("Press q to quit.")

	return tea.NewView(content)
}

func main() {
	p := tea.NewProgram(model{})

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
