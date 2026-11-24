package main

import (
	"maps"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

const maxDots = 3

var (
	maxTableHeight = 7
	maxTableWidth  = 120
	baseStyle      = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240"))
)

type exitMsg struct{}
type tickMsg time.Time
type clearStatusMsg struct{}

func (m model) exitCmd() tea.Msg {
	if m.cleanup != nil {
		m.cleanup()
	}
	return exitMsg{}
}
func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type model struct {
	ses           *torrent.Session
	width, height int
	table         table.Model
	input         textinput.Model
	spinner       spinner.Model
	torrents      map[int]*torrent.Torrent
	rows          []table.Row
	quitting      bool
	status        string
	err           error
	cleanup       func()
}

func newModel(ses *torrent.Session, cleanup func()) model {

	columns := []table.Column{
		{Title: "Name", Width: 15},
		{Title: "Status", Width: 14},
		{Title: "Size", Width: 10},
		{Title: "Progress", Width: 10},
		{Title: "Peers", Width: 7},
		{Title: "Down Speed", Width: 12},
		{Title: "Up Speed", Width: 12},
		{Title: "ETA", Width: 9},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithHeight(maxTableHeight),
		table.WithWidth(maxTableWidth),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)

	t.SetStyles(s)

	ti := textinput.New()
	ti.Placeholder = "magnet link or .torrent file path ..."
	ti.Focus()
	ti.CharLimit = 1024

	sp := spinner.New()
	sp.Spinner = spinner.Ellipsis
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	torrents := ses.ListTorrents()
	m := model{
		ses:      ses,
		table:    t,
		input:    ti,
		spinner:  sp,
		torrents: make(map[int]*torrent.Torrent, len(torrents)),
		cleanup:  cleanup,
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
			if m.quitting {
				return m, nil
			}
			m.quitting = true
			return m, tea.Batch(m.spinner.Tick, m.exitCmd)
		case "enter":
			if m.input.Focused() {
				return m, addURICmd(m.ses, m.input.Value())
			}
			return m, tea.Batch(
				tea.Printf("Let's go to %s!", m.table.SelectedRow()[1]),
			)
		case "tab":
			if m.table.Focused() {
				m.table.Blur()
				m.input.Focus()
			} else {
				m.table.Focus()
				m.input.Blur()
			}
		}
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		return m, fetchRowsCmd(maps.Clone(m.torrents))
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case rowsUpdateMsg:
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
	case exitMsg:
		return m, tea.Quit
	}

	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {

	var str string
	if m.quitting {
		frame := m.spinner.View()
		pad := strings.Repeat(" ", max(maxDots-lipgloss.Width(frame), 0))
		str = "Exiting, please wait" + frame + pad
		str = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, str)
		v := tea.NewView(str)
		v.AltScreen = true
		return v
	}

	var table string
	tableHeight := min(maxTableHeight, m.height-6)
	tableWidth := min(maxTableWidth, m.width-6)
	if len(m.rows) > 0 {
		m.table.SetHeight(tableHeight)
		m.table.SetWidth(tableWidth)
		m.table.SetRows(m.rows)
		columns := m.table.Columns()
		if len(columns) > 0 {
			columns[0].Width = 12
			m.table.SetColumns(columns)
		}
		table = baseStyle.Render(m.table.View()) + "\n  " + m.table.HelpView() + "\n"
	}

	inputBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Yellow).
		Width(tableWidth).
		Padding(0, 1).
		Render(m.input.View())

	str = lipgloss.JoinVertical(lipgloss.Left, table, inputBox)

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
