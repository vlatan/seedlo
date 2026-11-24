package main

import (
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

	headerStyle = lipgloss.NewStyle().Foreground(purple).Bold(true).Padding(0, 1).Align(lipgloss.Center)
	cellStyle   = lipgloss.NewStyle().Padding(0, 1).MaxHeight(1).AlignVertical(lipgloss.Center)
)

type clearStatusMsg struct{}
type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type model struct {
	ses           *torrent.Session
	width, height int
	torrents      map[int]*torrent.Torrent
	rows          [][]string
	input         textinput.Model
	quitting      bool
	status        string
	err           error
}

func initialModel(ses *torrent.Session) model {

	torrents := ses.ListTorrents()

	ti := textinput.New()
	ti.Placeholder = "magnet link or .torrent file path ..."
	ti.Focus()
	ti.CharLimit = 1024

	m := model{
		ses:      ses,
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
			return m, tea.Quit
		case "enter":
			return m, addURICmd(m.ses, m.input.Value())
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		return m, fetchRowsCmd(maps.Clone(m.torrents))
	case rowsMsg:
		m.rows = msg
		return m, tickCmd() // arm the next tick after rows update
	case addURIMsg:
		switch {
		case msg.err != nil:
			m.err = msg.err
			m.status = ""
		case msg.duplicate:
			m.err = nil
			m.status = "Already added: " + msg.tor.Name()
			m.input.Reset()
		default:
			m.err = nil
			m.torrents[len(m.torrents)] = msg.tor
			m.status = "Added: " + msg.tor.Name()
			m.input.Reset()
		}
		return m, tea.Tick(3*time.Second, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	case clearStatusMsg:
		m.status = "" // leave m.err as it is
	}

	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {

	if m.quitting {
		return tea.NewView("Give us a moment to clean up...\n")
	}

	tableWidth := min(maxTableWidth, m.width-6)
	widths := []int{0, 14, 10, 10, 7, 12, 12, 9}

	var str string
	if len(m.rows) > 0 {
		str = table.New().
			Border(lipgloss.RoundedBorder()).
			BorderStyle(lipgloss.NewStyle().Foreground(purple)).
			StyleFunc(func(row, col int) lipgloss.Style {

				if row == table.HeaderRow {
					return headerStyle
				}

				s := cellStyle
				if col >= 1 {
					s = s.Width(widths[col])
				}

				if col == 1 {
					s = s.Align(lipgloss.Center)
				}

				if col >= 2 {
					s = s.AlignHorizontal(lipgloss.Right)
				}

				switch row % 2 {
				case 0:
					s = s.Foreground(gray)
				default:
					s = s.Foreground(lightGray)
				}

				return s
			}).
			Width(tableWidth).
			Wrap(false).
			Headers("Name", "Status", "Size", "Progress", "Peers", "Down Speed", "Up Speed", "ETA").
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

	statusMsg, statusColor := m.status, lipgloss.Color("8") // gray
	if m.err != nil {
		statusMsg, statusColor = m.err.Error(), lipgloss.Red
	}

	statusLine := lipgloss.NewStyle().
		Foreground(statusColor).
		Width(tableWidth).
		Align(lipgloss.Left).
		Render(statusMsg)

	str = lipgloss.JoinVertical(lipgloss.Left, str, statusLine)
	str = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, str)

	v := tea.NewView(str)
	v.AltScreen = true

	return v
}
