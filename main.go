package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"fmt"
	"os"
	"strings"
)

const totalLessons = 8

type model struct {
	selectedModule  int
	selectedLesson  int
	expandedModules map[int]bool
	selectedItem    int
	currentScreen   string
	width           int
	height          int
}

type visibleItem struct {
	moduleIndex int
	lessonIndex int
	isLesson    bool
}

var (
	accentColor = lipgloss.Color("#B38BFA")
	textColor   = lipgloss.Color("#F4F4F5")
	mutedColor  = lipgloss.Color("#71717A")
	selectBg    = lipgloss.Color("#59318A")

	appStyle = lipgloss.NewStyle().
			Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(textColor)

	helpStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	arrowStyle = lipgloss.NewStyle().
			Foreground(accentColor)

	moduleStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Padding(0, 2)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(selectBg).
			Padding(0, 2)

	lessonStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Padding(0, 2)

	keycapStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Padding(0, 1)

	helpLabelStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Padding(0, 2, 0, 1)
)

// visibleItems returns all currently visible modules and lessons.
func (m model) visibleItems() []visibleItem {
	var items []visibleItem

	for i, module := range modules {
		items = append(items, visibleItem{
			moduleIndex: i,
			isLesson:    false,
		})

		if m.expandedModules[i] {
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

// Interaction Responsible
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
					// Expand or collapse the selected module.
					m.expandedModules[item.moduleIndex] = !m.expandedModules[item.moduleIndex]
				} else {
					// Open the selected lesson.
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

// Turn our state into interactive UI
func (m model) View() tea.View {
	if len(modules) == 0 {
		v := tea.NewView("No modules available.")
		v.AltScreen = true
		return v
	}

	if m.currentScreen == "lesson" {
		if m.selectedModule < 0 || m.selectedModule >= len(modules) {
			v := tea.NewView("Invalid module selection.")
			v.AltScreen = true
			return v
		}

		currentModule := modules[m.selectedModule]

		if m.selectedLesson < 0 || m.selectedLesson >= len(currentModule.Lessons) {
			v := tea.NewView("Invalid lesson selection.")
			v.AltScreen = true
			return v
		}

		selectedLesson := currentModule.Lessons[m.selectedLesson]

		lessonContent, err := LoadLesson(selectedLesson.File)
		if err != nil {
			v := tea.NewView("Failed to load lesson: " + err.Error())
			v.AltScreen = true
			return v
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
			v := tea.NewView(lessonContent)
			v.AltScreen = true
			return v
		}

		renderedContent, err := renderer.Render(lessonContent)
		if err != nil {
			v := tea.NewView(lessonContent)
			v.AltScreen = true
			return v
		}

		v := tea.NewView(renderedContent)
		v.AltScreen = true
		return v
	}

	contentWidth := m.width - 4
	if contentWidth < 20 {
		contentWidth = 20
	}

	selectedWidth := contentWidth
	if selectedWidth > 60 {
		selectedWidth = 60
	}

	header := lipgloss.JoinHorizontal(
		lipgloss.Center,
		"  ",
		titleStyle.Render("DockerTutor"),
		helpStyle.Render("  │  "),
		subtitleStyle.Render("Learn Docker. One command at a time."),
	)

	divider := lipgloss.NewStyle().
		Foreground(accentColor).
		Render(strings.Repeat("─", contentWidth))

	topSection := header + "\n" + divider

	items := m.visibleItems()
	selectedRowStyle := selectedStyle.Width(selectedWidth)

	var rows []string
	firstModule := true

	for i, item := range items {
		if !item.isLesson {
			// Add breathing room before each new module.
			if !firstModule {
				rows = append(rows, "")
			}
			firstModule = false

			module := modules[item.moduleIndex]
			arrow := "▶"
			if m.expandedModules[item.moduleIndex] {
				arrow = "▼"
			}

			label := fmt.Sprintf("%02d %s", item.moduleIndex+1, module.Title)

			if i == m.selectedItem {
				rows = append(rows, selectedRowStyle.Render(arrow+"   "+label))
			} else {
				rows = append(rows, moduleStyle.Render(arrowStyle.Render(arrow)+"   "+label))
			}

			continue
		}

		lesson := modules[item.moduleIndex].Lessons[item.lessonIndex]
		label := fmt.Sprintf("       %02d %s", item.lessonIndex+1, lesson.Title)

		if i == m.selectedItem {
			rows = append(rows, selectedRowStyle.Render(label))
		} else {
			rows = append(rows, lessonStyle.Render(label))
		}
	}

	listSection := strings.Join(rows, "\n")

	footerKeys := lipgloss.JoinHorizontal(
		lipgloss.Center,
		keycapStyle.Render("↑↓"),
		helpLabelStyle.Render("Navigate"),
		keycapStyle.Render("Enter"),
		helpLabelStyle.Render("Select"),
		keycapStyle.Render("q"),
		helpLabelStyle.Render("Quit"),
	)

	bottomSection := divider + "\n" + footerKeys

	innerHeight := m.height - 2
	usedHeight := lipgloss.Height(topSection) + 2 + lipgloss.Height(listSection) + lipgloss.Height(bottomSection)
	spacerHeight := innerHeight - usedHeight
	if spacerHeight < 1 {
		spacerHeight = 1
	}
	spacer := strings.Repeat("\n", spacerHeight+1)

	ui := appStyle.Render(topSection + "\n\n\n" + listSection + spacer + bottomSection)

	v := tea.NewView(ui)
	v.AltScreen = true
	return v
}

func main() {
	p := tea.NewProgram(model{
		currentScreen:   "modules",
		expandedModules: make(map[int]bool),
	})

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
