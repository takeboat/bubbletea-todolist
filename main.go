package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Todo represents a todo item
type Todo struct {
	Text string
	Done bool
}

// Model holds the application state
type Model struct {
	todos      []Todo
	cursor     int
	selected   map[int]struct{}
	inputting  bool
	inputValue string
	err        error
}

// InitialModel returns the initial model
func InitialModel() Model {
	return Model{
		todos: []Todo{
			{Text: "Learn Bubbletea", Done: false},
			{Text: "Build awesome TUI apps", Done: false},
			{Text: "Enjoy Go programming", Done: true},
		},
		selected:  make(map[int]struct{}),
		inputting: false,
	}
}

// Init initializes the application
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Always allow quit
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}

		// Handle input mode
		if m.inputting {
			switch msg.String() {
			case "enter":
				// Add new todo
				if strings.TrimSpace(m.inputValue) != "" {
					m.todos = append(m.todos, Todo{
						Text: m.inputValue,
						Done: false,
					})
					m.cursor = len(m.todos) - 1
				}
				m.inputting = false
				m.inputValue = ""

			case "esc":
				// Cancel input
				m.inputting = false
				m.inputValue = ""

			case "backspace":
				if len(m.inputValue) > 0 {
					m.inputValue = m.inputValue[:len(m.inputValue)-1]
				}

			default:
				// Handle character input (including space and all other characters)
				if len(msg.String()) == 1 {
					m.inputValue += msg.String()
				}
			}
			return m, nil
		}

		// Handle normal mode
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.todos)-1 {
				m.cursor++
			}

		case "enter":
			// Do nothing in normal mode

		case "a":
			// Start adding a new todo
			m.inputting = true
			m.inputValue = ""

		case " ":
			// Toggle todo completion
			if len(m.todos) > 0 {
				m.todos[m.cursor].Done = !m.todos[m.cursor].Done
			}

		case "d", "x":
			// Delete todo
			if len(m.todos) > 0 {
				m.todos = append(m.todos[:m.cursor], m.todos[m.cursor+1:]...)
				if m.cursor >= len(m.todos) && m.cursor > 0 {
					m.cursor--
				}
			}
		}
	}

	return m, nil
}

// View renders the UI
func (m Model) View() string {
	var b strings.Builder

	// Styles
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF06B7")).
		Background(lipgloss.Color("#313244")).
		Padding(0, 2).
		MarginBottom(1)

	cursorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#89B4FA")).
		Bold(true)

	doneStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#45475A")).
		Strikethrough(true)

	todoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CDD6F4"))

	highlightStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F9E2AF")).
		Background(lipgloss.Color("#313244")).
		Padding(0, 1)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6C7086")).
		MarginTop(1)

	// Title
	b.WriteString(titleStyle.Render("📝 Todo List"))
	b.WriteString("\n\n")

	// Input prompt
	if m.inputting {
		b.WriteString(highlightStyle.Render("Add new todo: " + m.inputValue + "_"))
		b.WriteString("\n\n")
	}

	// Todos
	if len(m.todos) == 0 {
		b.WriteString(todoStyle.Render("No todos yet. Press 'a' to add one!"))
		b.WriteString("\n")
	} else {
		for i, todo := range m.todos {
			cursor := " "
			if i == m.cursor && !m.inputting {
				cursor = ">"
			}

			// Todo text
			text := todo.Text
			if todo.Done {
				text = doneStyle.Render(todo.Text)
			} else {
				text = todoStyle.Render(todo.Text)
			}

			// Status icon
			status := "[ ]"
			if todo.Done {
				status = "[✓]"
			}

			// Highlight selected
			line := fmt.Sprintf("%s %s %s", cursor, status, text)
			if i == m.cursor && !m.inputting {
				line = cursorStyle.Render(line)
			}

			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	// Help text
	b.WriteString("\n")
	help := `
  ↑/k: up    ↓/j: down    space: toggle    d/x: delete
  a: add new todo    enter: finish input    q/ctrl+c: quit
	`
	b.WriteString(helpStyle.Render(strings.TrimSpace(help)))

	return b.String()
}

func main() {
	p := tea.NewProgram(InitialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
	}
}
