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
	expandedModule int
	selectedItem   int
	currentScreen  string
	width          int
	height         int
}

type visibleItem struct {
	moduleIndex int
	lessonIndex int
	isLesson    bool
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

	lessonStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A1A1AA"))
)

// visibleItems returns all currently visible modules and lessons.
func (m model) visibleItems() []visibleItem {
	var items []visibleItem

	for i, module := range modules {
		items = append(items, visibleItem{
			moduleIndex: i,
			isLesson:    false,
		})

		if i == m.expandedModule {
			for j := range module.Lessons {
				items = append(items, visibleItem{
					moduleIndex: i,
					lessonIndex: j,
					isLesson:    true,
				})
			}
		}
	}

	return items
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {

		case "q", "ctrl+c":
			return m, tea.Quit

		case "up":
			if m.currentScreen == "modules" && m.selectedItem > 0 {
				m.selectedItem--
			}
			return m, nil

		case "down":
			if m.currentScreen == "modules" {
				items := m.visibleItems()

				if m.selectedItem < len(items)-1 {
					m.selectedItem++
				}
			}
			return m, nil

		case "enter":
			if m.currentScreen == "modules" {
				items := m.visibleItems()

				if m.selectedItem < 0 || m.selectedItem >= len(items) {
					return m, nil
				}

				item := items[m.selectedItem]

				if !item.isLesson {
					if m.expandedModule == item.moduleIndex {
						m.expandedModule = -1
					} else {
						m.expandedModule = item.moduleIndex
					}
				} else {
					m.selectedModule = item.moduleIndex
					m.selectedLesson = item.lessonIndex
					m.currentScreen = "lesson"
				}
			}
			return m, nil

		case "esc":
			if m.currentScreen == "lesson" {
				m.currentScreen = "modules"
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
	if len(modules) == 0 {
		return tea.NewView("No modules available.")
	}

	if m.currentScreen == "lesson" {
		if m.selectedModule < 0 || m.selectedModule >= len(modules) {
			return tea.NewView("Invalid module selection.")
		}

		currentModule := modules[m.selectedModule]

		if m.selectedLesson < 0 || m.selectedLesson >= len(currentModule.Lessons) {
			return tea.NewView("Invalid lesson selection.")
		}

		selectedLesson := currentModule.Lessons[m.selectedLesson]

		lessonContent, err := LoadLesson(selectedLesson.File)
		if err != nil {
			return tea.NewView("Failed to load lesson: " + err.Error())
		}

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

	content := titleStyle.Render("DockerTutor") + "\n" +
		subtitleStyle.Render("Learn Docker. One command at a time.") + "\n\n"

	items := m.visibleItems()

	var list string

	for i, item := range items {
		if item.isLesson {
			lesson := modules[item.moduleIndex].Lessons[item.lessonIndex]

			line := "    " + lesson.Title

			if i == m.selectedItem {
				list += selectedStyle.Render("  > "+line) + "\n"
			} else {
				list += lessonStyle.Render("  "+line) + "\n"
			}
		} else {
			module := modules[item.moduleIndex]

			prefix := "  "
			if item.moduleIndex == m.expandedModule {
				prefix = "▾ "
			} else {
				prefix = "▸ "
			}

			line := prefix + module.Title

			if i == m.selectedItem {
				list += selectedStyle.Render("> "+line) + "\n"
			} else {
				list += line + "\n"
			}
		}
	}

	help := helpStyle.Render("↑/↓ Navigate • Enter Expand/Open • q Quit")

	return tea.NewView(content + list + "\n" + help)
}

func main() {
	p := tea.NewProgram(model{
		currentScreen:  "modules",
		expandedModule: -1,
	})

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
