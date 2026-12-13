package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
)

const totalLessons = 8

type model struct {
	selectedModule int
	selectedLesson int
	currentScreen  string
	width          int
	height         int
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
			switch m.currentScreen {
			case "modules":
				if m.selectedModule < len(modules)-1 {
					m.selectedModule++
				}

			case "lessons":
				currentModule := modules[m.selectedModule]

				if m.selectedLesson < len(currentModule.Lessons)-1 {
					m.selectedLesson++
				}
			}

			return m, nil

		case "up":
			switch m.currentScreen {
			case "modules":
				if m.selectedModule > 0 {
					m.selectedModule--
				}

			case "lessons":
				if m.selectedLesson > 0 {
					m.selectedLesson--
				}
			}

			return m, nil

		case "enter":
			switch m.currentScreen {
			case "modules":
				m.currentScreen = "lessons"
				m.selectedLesson = 0

			case "lessons":
				m.currentScreen = "lesson"
			}

			return m, nil

		case "esc":
			switch m.currentScreen {
			case "lesson":
				m.currentScreen = "lessons"

			case "lessons":
				m.currentScreen = "modules"
				m.selectedLesson = 0
			}

			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}

	return m, nil
}

func (m model) View() tea.View {
	content := titleStyle.Render("DockerTutor") + "\n\n" +
		subtitleStyle.Render("Learn Docker. One command at a time.") + "\n\n" +
		helpStyle.Render("Press q to quit.")

	var modulesList string

	for i := 0; i < len(modules); i++ {
		if i == m.selectedModule {
			module := fmt.Sprintf("> %02d  %s", i+1, modules[i].Title)
			modulesList += selectedStyle.Render(module) + "\n"
		} else {
			module := fmt.Sprintf("  %02d  %s", i+1, modules[i].Title)
			modulesList += module + "\n"
		}
	}

	if len(modules) == 0 {
		return tea.NewView("No modules available.")
	}

	if m.selectedModule < 0 || m.selectedModule >= len(modules) {
		return tea.NewView("Invalid module selection.")
	}

	currentModule := modules[m.selectedModule]

	if len(currentModule.Lessons) == 0 {
		return tea.NewView("No lessons available in this module.")
	}

	if m.selectedLesson < 0 || m.selectedLesson >= len(currentModule.Lessons) {
		return tea.NewView("Invalid lesson selection.")
	}

	var lessonsList string

	for i := 0; i < len(currentModule.Lessons); i++ {
		if i == m.selectedLesson {
			lesson := fmt.Sprintf("> %02d  %s", i+1, currentModule.Lessons[i].Title)
			lessonsList += selectedStyle.Render(lesson) + "\n"
		} else {
			lesson := fmt.Sprintf("  %02d  %s", i+1, currentModule.Lessons[i].Title)
			lessonsList += lesson + "\n"
		}
	}

	selectedLesson := currentModule.Lessons[m.selectedLesson]

	lessonContent, err := LoadLesson(selectedLesson.File)
	if err != nil {
		lessonContent = "Failed to load lesson: " + err.Error()
	}

	switch m.currentScreen {
	case "modules":
		return tea.NewView(content + "\n\n" + modulesList)

	case "lessons":
		moduleTitle := titleStyle.Render(currentModule.Title)

		return tea.NewView(
			content + "\n\n" +
				moduleTitle + "\n\n" +
				lessonsList,
		)

	case "lesson":
		// To not start from the beginning
		wrapWidth := m.width - 8

		if wrapWidth < 20 {
			wrapWidth = 20
		}

		renderer, err := glamour.NewTermRenderer(
			glamour.WithStylePath("dark"),
			glamour.WithWordWrap(wrapWidth),
		)
		if err != nil {
			return tea.NewView(lessonContent)
		}

		renderedContent, err := renderer.Render(lessonContent)
		if err != nil {
			return tea.NewView(lessonContent)
		}

		return tea.NewView(renderedContent)
	}

	return tea.NewView(content + "\n\n" + modulesList)
}

func main() {
	p := tea.NewProgram(model{
		currentScreen: "modules",
	})

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
