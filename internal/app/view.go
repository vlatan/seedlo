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
	baseStyle      = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder())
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

	inputBox := baseStyle.BorderForeground(inputBorderColor).
		Width(m.table.Width()+2). // account for horizontal padding
		Padding(0, 1).
		Render(m.input.View())

	core := lipgloss.JoinVertical(lipgloss.Left, table, inputBox)
	below := m.help.View(m.keys)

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
			Width(m.table.Width() - 2).
			Align(lipgloss.Left).
			Render(msg)
		below = lipgloss.JoinVertical(lipgloss.Left, below, statusLine)
	}

	spacer := lipgloss.NewStyle().Height(lipgloss.Height(below)).Render("")
	pad := lipgloss.NewStyle().Height(3).Render("") // Raise the core from the true center
	block := lipgloss.JoinVertical(lipgloss.Left, spacer, core, below, pad)
	str := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, block)

	v := tea.NewView(str)
	v.AltScreen = true

	return v
}
