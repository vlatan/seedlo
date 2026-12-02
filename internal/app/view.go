package app

import (
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const maxDots = 3

var (
	maxTableHeight = 8
	maxTableWidth  = 120
	infoColor      = lipgloss.Color("#22c55e")
	warnColor      = lipgloss.Color("#eab308")
	dangerColor    = lipgloss.Color("#ef4444")
	headerStyle    = lipgloss.NewStyle().Align(lipgloss.Center).Faint(true)
	baseStyle      = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder())
)

func (m model) View() tea.View {

	if m.quitting {
		frame := m.spinner.View()
		pad := strings.Repeat(" ", max(maxDots-lipgloss.Width(frame), 0))
		str := "Exiting, please wait" + frame + pad
		str = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, str)
		v := tea.NewView(str)
		v.AltScreen = true
		return v
	}

	inputBorderColor, tableBorderColor := lipgloss.Color("3"), lipgloss.Color("240")
	if m.table.Focused() {
		inputBorderColor, tableBorderColor = lipgloss.Color("240"), lipgloss.Color("3")
	}

	table := baseStyle.BorderForeground(tableBorderColor).
		Render(m.table.View())

	tableWidth := lipgloss.Width(table)

	inputBox := baseStyle.BorderForeground(inputBorderColor).
		Width(tableWidth).
		Padding(0, 1).
		Render(m.input.View())

	version := headerStyle.Width(tableWidth).Render("seedlo", m.version)

	core := lipgloss.JoinVertical(lipgloss.Left, version, table, inputBox)
	footer := m.help.View(m.keys)

	var msg string
	var msgColor color.Color

	switch {
	case m.pending != nil:
		msg, msgColor = m.status, dangerColor
	case m.err != nil:
		msg, msgColor = "[WARN] "+m.err.Error(), warnColor
	case m.status != "":
		msg, msgColor = "[OK] "+m.status, infoColor
	}

	if msg != "" {
		statusLine := lipgloss.NewStyle().
			Foreground(msgColor).
			Width(tableWidth).
			Align(lipgloss.Left).
			Render(msg)
		footer = lipgloss.JoinVertical(lipgloss.Left, footer, statusLine)
	}

	spacer := lipgloss.NewStyle().Height(lipgloss.Height(footer)).Render("")
	pad := lipgloss.NewStyle().Height(3).Render("") // Raise the core from the true center
	block := lipgloss.JoinVertical(lipgloss.Left, spacer, core, footer, pad)
	str := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, block)

	v := tea.NewView(str)
	v.AltScreen = true

	return v
}
