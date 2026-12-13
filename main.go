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

const lessonGlamourStyle = `{
	"document": {
		"color": "#F4F4F5",
		"margin": 0
	},
	"heading": {
		"color": "#B38BFA",
		"bold": true,
		"block_suffix": "\n"
	},
	"h1": {
		"prefix": "",
		"suffix": "",
		"color": "#B38BFA",
		"bold": true
	},
	"h2": {
		"prefix": "│ ",
		"color": "#B38BFA",
		"bold": true
	},
	"h3": {
		"prefix": "│ ",
		"color": "#C4B5FD",
		"bold": true
	},
	"h4": {
		"prefix": "  ",
		"color": "#C4B5FD",
		"bold": true
	},
	"paragraph": {},
	"strong": {
		"bold": true,
		"color": "#FFFFFF"
	},
	"emph": {
		"italic": true
	},
	"list": {
		"level_indent": 2
	},
	"item": {
		"block_prefix": "• "
	},
	"enumeration": {
		"block_prefix": ". "
	},
	"code": {
		"prefix": " ",
		"suffix": " ",
		"color": "#E9D5FF",
		"background_color": "#3B1D63"
	},
	"code_block": {
		"color": "#E4E4E7",
		"margin": 2,
		"chroma": {
			"text": { "color": "#E4E4E7" },
			"keyword": { "color": "#B38BFA" },
			"string": { "color": "#86EFAC" },
			"comment": { "color": "#71717A" },
			"number": { "color": "#F9A8D4" }
		}
	},
	"block_quote": {
		"indent": 1,
		"indent_token": "│ ",
		"color": "#D4D4D8"
	},
	"horizontal_rule": {
		"color": "#71717A",
		"format": "\n────────\n"
	},
	"link": {
		"color": "#B38BFA",
		"underline": true
	},
	"link_text": {
		"color": "#C4B5FD",
		"bold": true
	}
}`

type model struct {
	selectedModule  int
	selectedLesson  int
	expandedModules map[int]bool
	selectedItem    int
	currentScreen   string
	lessonLines     []string
	scrollOffset    int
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

	lessonBodyStyle = lipgloss.NewStyle().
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

func (m model) lessonViewportHeight() int {
	h := m.height - 10
	if h < 1 {
		return 1
	}
	return h
}

func (m model) maxScroll() int {
	maxOffset := len(m.lessonLines) - m.lessonViewportHeight()
	if maxOffset < 0 {
		return 0
	}
	return maxOffset
}

func (m *model) renderCurrentLesson() {
	if m.selectedModule < 0 || m.selectedModule >= len(modules) {
		m.lessonLines = []string{"Invalid module selection."}
		return
	}

	currentModule := modules[m.selectedModule]
	if m.selectedLesson < 0 || m.selectedLesson >= len(currentModule.Lessons) {
		m.lessonLines = []string{"Invalid lesson selection."}
		return
	}

	selectedLesson := currentModule.Lessons[m.selectedLesson]

	lessonContent, err := LoadLesson(selectedLesson.File)
	if err != nil {
		m.lessonLines = []string{"Failed to load lesson: " + err.Error()}
		return
	}

	wrapWidth := m.width - 8
	if wrapWidth < 20 {
		wrapWidth = 20
	}

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStylesFromJSONBytes([]byte(lessonGlamourStyle)),
		glamour.WithWordWrap(wrapWidth),
	)
	if err != nil {
		m.lessonLines = strings.Split(strings.Trim(lessonContent, "\n"), "\n")
		return
	}

	renderedContent, err := renderer.Render(lessonContent)
	if err != nil {
		m.lessonLines = strings.Split(strings.Trim(lessonContent, "\n"), "\n")
		return
	}

	m.lessonLines = strings.Split(strings.Trim(renderedContent, "\n"), "\n")

	if maxOffset := m.maxScroll(); m.scrollOffset > maxOffset {
		m.scrollOffset = maxOffset
	}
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

		case "up", "k":
			if m.currentScreen == "modules" && m.selectedItem > 0 {
				m.selectedItem--
			} else if m.currentScreen == "lesson" && m.scrollOffset > 0 {
				m.scrollOffset--
			}
			return m, nil

		case "down", "j":
			if m.currentScreen == "modules" {
				items := m.visibleItems()

				if m.selectedItem < len(items)-1 {
					m.selectedItem++
				}
			} else if m.currentScreen == "lesson" {
				if m.scrollOffset < m.maxScroll() {
					m.scrollOffset++
				}
			}
			return m, nil

		case "pgup":
			if m.currentScreen == "lesson" {
				m.scrollOffset -= m.lessonViewportHeight()
				if m.scrollOffset < 0 {
					m.scrollOffset = 0
				}
			}
			return m, nil

		case "pgdown":
			if m.currentScreen == "lesson" {
				m.scrollOffset += m.lessonViewportHeight()
				if maxOffset := m.maxScroll(); m.scrollOffset > maxOffset {
					m.scrollOffset = maxOffset
				}
			}
			return m, nil

		case "left":
			if m.currentScreen == "lesson" {
				if m.selectedLesson > 0 {
					m.selectedLesson--
					m.scrollOffset = 0
					m.renderCurrentLesson()
				} else if m.selectedModule > 0 {
					m.selectedModule--
					m.selectedLesson = len(modules[m.selectedModule].Lessons) - 1
					m.scrollOffset = 0
					m.renderCurrentLesson()
				}
			}
			return m, nil

		case "right":
			if m.currentScreen == "lesson" {
				currentModule := modules[m.selectedModule]
				if m.selectedLesson < len(currentModule.Lessons)-1 {
					m.selectedLesson++
					m.scrollOffset = 0
					m.renderCurrentLesson()
				} else if m.selectedModule < len(modules)-1 {
					m.selectedModule++
					m.selectedLesson = 0
					m.scrollOffset = 0
					m.renderCurrentLesson()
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
					m.scrollOffset = 0
					m.currentScreen = "lesson"
					m.renderCurrentLesson()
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
		if m.currentScreen == "lesson" {
			m.renderCurrentLesson()
		}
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

	contentWidth := m.width - 4
	if contentWidth < 20 {
		contentWidth = 20
	}

	divider := lipgloss.NewStyle().
		Foreground(accentColor).
		Render(strings.Repeat("─", contentWidth))

	if m.currentScreen == "lesson" {
		currentModule := modules[m.selectedModule]
		selectedLesson := currentModule.Lessons[m.selectedLesson]

		leftHeader := lipgloss.JoinHorizontal(
			lipgloss.Center,
			"  ",
			titleStyle.Render("DockerTutor"),
			helpStyle.Render("  │  "),
			subtitleStyle.Render("Learn Docker. One command at a time."),
		)

		rightHeader := subtitleStyle.Render(
			fmt.Sprintf("[ %02d %s / %02d %s ]  ", m.selectedModule+1, currentModule.Title, m.selectedLesson+1, selectedLesson.Title),
		)

		gap := contentWidth - lipgloss.Width(leftHeader) - lipgloss.Width(rightHeader)
		if gap < 1 {
			gap = 1
		}

		topSection := leftHeader + strings.Repeat(" ", gap) + rightHeader + "\n" + divider

		viewportHeight := m.lessonViewportHeight()
		start := m.scrollOffset
		if maxOffset := m.maxScroll(); start > maxOffset {
			start = maxOffset
		}
		end := start + viewportHeight
		if end > len(m.lessonLines) {
			end = len(m.lessonLines)
		}

		visibleLines := make([]string, 0, viewportHeight)
		if start < len(m.lessonLines) {
			visibleLines = append(visibleLines, m.lessonLines[start:end]...)
		}
		for len(visibleLines) < viewportHeight {
			visibleLines = append(visibleLines, "")
		}

		body := lessonBodyStyle.Render(strings.Join(visibleLines, "\n"))

		footerKeys := lipgloss.JoinHorizontal(
			lipgloss.Center,
			keycapStyle.Render("↑↓"),
			helpLabelStyle.Render("Scroll"),
			keycapStyle.Render("←/→"),
			helpLabelStyle.Render("Previous / Next"),
			keycapStyle.Render("Esc"),
			helpLabelStyle.Render("Back to Modules"),
			keycapStyle.Render("q"),
			helpLabelStyle.Render("Quit"),
		)

		bottomSection := divider + "\n" + footerKeys

		ui := appStyle.Render(topSection + "\n\n" + body + "\n\n" + bottomSection)

		v := tea.NewView(ui)
		v.AltScreen = true
		return v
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
