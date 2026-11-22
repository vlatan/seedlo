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
	width    int
	height   int
	rows     [][]string
	input    textinput.Model
	quitting bool
}

func newModel() model {
	ti := textinput.New()
	ti.Placeholder = "magnet ling or .torrent file path ..."
	ti.SetVirtualCursor(false)
	ti.Focus()
	ti.CharLimit = 256
	return model{width: 100, input: ti}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			// TODO: Validate the entry
			m.rows = append(m.rows, []string{m.input.Value(), "n/a", "n/a"})
			m.input.Reset()
			return m, cmd
		}
	case tea.WindowSizeMsg:
		m.width, m.height = min(m.width, msg.Width), msg.Height-2
	}

	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {

	var str string
	if len(m.rows) > 0 {
		str = table.New().
			Border(lipgloss.RoundedBorder()).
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
			Width(m.width).
			Height(m.height).
			Headers("LANGUAGE", "FORMAL", "INFORMAL").
			Rows(m.rows...).
			Wrap(true).
			Render()

		if len(str) > 0 {
			str += "\n"
		}
	}

	var c *tea.Cursor
	if !m.input.VirtualCursor() {
		c = m.input.Cursor()
		c.Y += lipgloss.Height(str)
		c.Position.X += 2 // left border (1) + left padding (1)
	}

	str += table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Yellow)).
		StyleFunc(func(_, _ int) lipgloss.Style {
			return lipgloss.NewStyle().Padding(0, 1)
		}).
		Width(m.width).
		Height(m.height).
		Rows([]string{m.input.View()}).
		Wrap(true).
		Render()

	if m.quitting {
		str += "\n"
	}

	v := tea.NewView(str)
	v.Cursor = c
	v.AltScreen = true

	return v
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
