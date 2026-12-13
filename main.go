
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const totalLessons = 8

type model struct{
	selectedLesson int
}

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
    // First, identify the message type.
    switch msg := msg.(type) {
    case tea.KeyPressMsg:

        // Then, identify which key was pressed.
        switch msg.String() {
        case "q", "ctrl+c":
            return m, tea.Quit

        case "down":
            if m.selectedLesson < totalLessons-1 {
                m.selectedLesson++
            }
            return m, nil

        case "up":
            if m.selectedLesson > 0 {
                m.selectedLesson--
            }
            return m, nil
        }
    }

    return m, nil
}

func (m model) View() tea.View {
	content := titleStyle.Render("DockerTutor") + "\n\n" +
		subtitleStyle.Render("Learn Docker. One command at a time.") + "\n\n" +
		helpStyle.Render("Press q to quit.")

		lessonInfo := fmt.Sprintf("Selected lesson: %d", m.selectedLesson)

	return tea.NewView(content + "\n\n" + lessonInfo)
}

func main() {
	p := tea.NewProgram(model{})

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
