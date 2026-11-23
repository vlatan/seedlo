package main

import (
	"fmt"
	"maps"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/cenkalti/rain/v2/torrent"
)

var (
	maxTableWidth = 120
	purple        = lipgloss.Color("99")
	gray          = lipgloss.Color("245")
	lightGray     = lipgloss.Color("241")

	headerStyle  = lipgloss.NewStyle().Foreground(purple).Bold(true).Align(lipgloss.Center)
	cellStyle    = lipgloss.NewStyle().Padding(0, 1).AlignVertical(lipgloss.Center)
	oddRowStyle  = cellStyle.Foreground(gray)
	evenRowStyle = cellStyle.Foreground(lightGray)
)

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

type model struct {
	session       *torrent.Session
	width, height int
	torrents      map[int]*torrent.Torrent
	rows          [][]string
	input         textinput.Model
	quitting      bool
	err           error
}

func initialModel(ses *torrent.Session) model {

	torrents := ses.ListTorrents()

	ti := textinput.New()
	ti.Placeholder = "magnet link ..."
	ti.Focus()
	ti.CharLimit = 1024

	m := model{
		session:  ses,
		torrents: make(map[int]*torrent.Torrent, len(torrents)),
		input:    ti,
	}

	for i, tor := range torrents {
		m.torrents[i] = tor
	}

	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, fetchRowsCmd(maps.Clone(m.torrents)))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			if err := m.session.StopAll(); err != nil {
				m.err = err
			}
			return m, tea.Quit
		case "enter":
			tor, duplicate, err := addURI(m.session, m.input.Value())
			if err != nil {
				return m, func() tea.Msg { return errMsg{err} }
			}

			if duplicate {
				err = fmt.Errorf("torrent already added: %s", tor.Name())
				return m, func() tea.Msg { return errMsg{err} }
			}

			m.torrents[len(m.torrents)] = tor
			m.input.Reset()
			return m, cmd
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		return m, fetchRowsCmd(maps.Clone(m.torrents))
	case rowsMsg:
		m.rows = msg
		return m, tickCmd() // arm the next tick after rows update
	case errMsg:
		m.err = msg
		return m, cmd
	}

	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {

	tableWidth := min(maxTableWidth, m.width-6)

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
			Width(tableWidth).
			Headers("Name", "Size", "Progress", "Status", "Peers", "Down Speed", "Up Speed", "ETA").
			Rows(m.rows...).
			Render()
	}

	input := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Yellow)).
		StyleFunc(func(_, _ int) lipgloss.Style {
			return lipgloss.NewStyle().Padding(0, 1)
		}).
		Width(tableWidth).
		Rows([]string{m.input.View()}).
		Render()

	str = lipgloss.JoinVertical(lipgloss.Left, str, input)

	if m.err != nil {
		errLine := lipgloss.NewStyle().
			Foreground(lipgloss.Red).
			Width(tableWidth).
			Align(lipgloss.Left).
			Render(m.err.Error())
		str = lipgloss.JoinVertical(lipgloss.Left, str, errLine)
	}

	str = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, str)

	if m.quitting {
		str += "\n"
	}

	v := tea.NewView(str)
	v.AltScreen = true

	return v
}
