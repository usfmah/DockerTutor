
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
	currentScreen string
}

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#B38BFA"))

	subtitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A1A1AA"))

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#71717A"))

	selectedStyle = lipgloss.NewStyle().
    Bold(true).
    Foreground(lipgloss.Color("#B38BFA"))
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
		case "enter":
   		 m.currentScreen = "lesson"
    		return m, nil
		case "esc":
   		m.currentScreen = "lessons"
    	return m, nil
        }
    }

    return m, nil
}


func (m model) View() tea.View {
    content := titleStyle.Render("DockerTutor") + "\n\n" +
        subtitleStyle.Render("Learn Docker. One command at a time.") + "\n\n" +
        helpStyle.Render("Press q to quit.")

			
	var lessonsList string

		for i := 0; i < len(lessons); i++ {
    	if i == m.selectedLesson {
			lesson := fmt.Sprintf("> %02d  %s", i+1, lessons[i])
			lessonsList += selectedStyle.Render(lesson) + "\n"
    	} else {
			lessonsList += fmt.Sprintf("  %02d  %s\n", i+1, lessons[i])
    	}
}

	switch m.currentScreen {
case "lessons":
    return tea.NewView(content + "\n\n" + lessonsList)

case "lesson":
    return tea.NewView("Lesson content will appear here.")
}




 	return tea.NewView(content + "\n\n" + lessonsList)
}


func main() {
	p := tea.NewProgram(model{
    currentScreen: "lessons",
	})

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
