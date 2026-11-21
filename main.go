package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

var (
	purple    = lipgloss.Color("99")
	gray      = lipgloss.Color("245")
	lightGray = lipgloss.Color("241")

	headerStyle  = lipgloss.NewStyle().Foreground(purple).Bold(true).Align(lipgloss.Center)
	cellStyle    = lipgloss.NewStyle().Padding(0, 1)
	oddRowStyle  = cellStyle.Foreground(gray)
	evenRowStyle = cellStyle.Foreground(lightGray)
)

type model struct {
	rows  [][]string
	table *table.Table
}

func newModel() model {

	m := model{
		rows: [][]string{
			{"Chinese", "您好", "你好"},
			{"Japanese", "こんにちは", "やあ"},
			{"Russian", "Здравствуйте", "Привет"},
			{"Spanish", "Hola", "¿Qué tal?"},
		},
	}

	m.table = table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(purple)).
		StyleFunc(func(row, _ int) lipgloss.Style {
			switch {
			case row == table.HeaderRow:
				return headerStyle
			case row%2 == 0:
				return evenRowStyle
			default:
				return oddRowStyle
			}
		}).
		Headers("LANGUAGE", "FORMAL", "INFORMAL").
		Rows(m.rows...).
		Wrap(true)

	m.table.Row("English", "You look absolutely fabulous.", "How's it going?")

	return m
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.table = m.table.Width(msg.Width).Height(msg.Height - 2)
	}

	return m, nil
}

func (m model) View() tea.View {
	return tea.NewView(m.table.Render())
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
