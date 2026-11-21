package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/textinput"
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
	rows     [][]string
	table    *table.Table
	input    textinput.Model
	quitting bool
}

func newModel() model {

	m := model{
		rows: [][]string{
			{"Chinese", "您好", "你好"},
			{"Japanese", "こんにちは", "やあ"},
			{"Russian", "Здравствуйте", "Привет"},
			{"Spanish", "Hola", "¿Qué tal?"},
			{"English", "You look absolutely fabulous.", "How's it going?"},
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

	ti := textinput.New()
	ti.Placeholder = "magnet or .torrent ..."
	ti.SetVirtualCursor(false)
	ti.Focus()
	ti.CharLimit = 256
	m.input = ti

	return m
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.table = m.table.Width(msg.Width).Height(msg.Height - 2)
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)

	return m, cmd
}

func (m model) View() tea.View {

	str := m.table.Render() + "\n"

	var c *tea.Cursor
	if !m.input.VirtualCursor() {
		c = m.input.Cursor()
		c.Y += lipgloss.Height(str + m.headerView())
	}

	str += lipgloss.JoinVertical(lipgloss.Top, m.headerView(), m.input.View(), m.footerView())
	if m.quitting {
		str += "\n"
	}

	v := tea.NewView(str)
	v.Cursor = c
	v.AltScreen = true

	return v
}

func (m model) headerView() string {
	return "Enter magnet link or .torrent filepath"
}

func (m model) footerView() string {
	return "\n(esc to quit)"
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
