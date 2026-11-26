package main

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

const maxDots = 3

var (
	maxTableHeight = 8
	maxTableWidth  = 120
	baseStyle      = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder())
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
	torrents      []*torrent.Torrent
	width, height int
	table         table.Model
	input         textinput.Model
	spinner       spinner.Model
	quitting      bool
	status        string
	err           error
	keys          keyMap
	help          help.Model
	cleanup       func()
}

func newModel(ses *torrent.Session, cleanup func()) model {

	columns := []table.Column{
		{Title: "Name", Width: 0}, // the only fluid column
		{Title: "Status", Width: 11},
		{Title: "Size", Width: 8},
		{Title: "Progress", Width: 8},
		{Title: "Peers", Width: 5},
		{Title: "Down Speed", Width: 10},
		{Title: "Up Speed", Width: 10},
		{Title: "ETA", Width: 7},
	}

	t := table.New(table.WithColumns(columns))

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

	return model{
		ses:     ses,
		table:   t,
		input:   ti,
		spinner: sp,
		keys:    keys,
		help:    help.New(),
		cleanup: cleanup,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, fetchTorrentsCmd(m.ses))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:

		// Global keys
		switch {
		case key.Matches(msg, m.keys.toggleFocus):
			m.help.ShowAll = false
			return m.toggleFocus()
		case key.Matches(msg, m.keys.quit):
			if m.quitting {
				return m, nil
			}
			m.quitting = true
			return m, tea.Batch(m.spinner.Tick, m.exitCmd)
		}

		// Focused input keys
		if m.input.Focused() && key.Matches(msg, m.keys.addTorrent) {
			return m, m.addURICmd()
		}

		// Full help on focused table
		if m.table.Focused() {
			if key.Matches(msg, m.keys.help) {
				m.help.ShowAll = !m.help.ShowAll
			}
		}

		// Focused table and selected row keys
		if t, ok := m.selectedTorrent(); ok && m.table.Focused() {
			switch {
			case key.Matches(msg, m.keys.detailsTorrent):
				return m, tea.Batch(
					tea.Printf("Let's go to %s!", m.table.SelectedRow()[0]),
				)
			case key.Matches(msg, m.keys.stopTorrent):
				return m, stopCmd(t)
			}
		}

	// Set widths/heights for the elements
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		tableHeight := min(maxTableHeight, m.height-6)
		m.table.SetHeight(tableHeight)
		tableWidth := min(maxTableWidth, m.width-6)
		m.resizeTable(tableWidth)
		m.help.SetWidth(tableWidth)
		m.input.SetWidth(max(tableWidth-6, 1))
	case tickMsg:
		if m.quitting {
			return m, nil
		}
		return m, fetchTorrentsCmd(m.ses)
	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case torrentsUpdateMsg:
		m.torrents = msg.torrents
		m.table.SetRows(msg.rows)
		return m, tickCmd() // arm a tick after each rows update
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
			m.status = "Added: " + msg.tor.Name()
			m.input.Reset()
		}
		return m, tea.Tick(3*time.Second, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	case clearStatusMsg:
		m.status = "" // leave m.err as it is
	case errMsg:
		m.err = msg
		m.status = ""
	case exitMsg:
		return m, tea.Quit
	}

	// Update input or table for each key press,
	// or msg that was not caught above
	if m.table.Focused() {
		m.table, cmd = m.table.Update(msg)
	} else {
		m.input, cmd = m.input.Update(msg)
	}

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

	statusMsg, statusColor := m.status, lipgloss.Yellow
	if m.err != nil {
		statusMsg, statusColor = m.err.Error(), lipgloss.Red
	}

	if statusMsg != "" {
		statusLine := lipgloss.NewStyle().
			Foreground(statusColor).
			Width(m.table.Width() - 2).
			Align(lipgloss.Left).
			Render(statusMsg)
		below = lipgloss.JoinVertical(lipgloss.Left, below, statusLine)
	}

	spacer := lipgloss.NewStyle().Height(lipgloss.Height(below)).Render("")
	pad := lipgloss.NewStyle().Height(3).Render("") // Raise the core from the true center
	block := lipgloss.JoinVertical(lipgloss.Left, spacer, core, below, pad)
	str = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, block)

	v := tea.NewView(str)
	v.AltScreen = true

	return v
}

func (m *model) resizeTable(total int) {
	const cellPad = 2                           // cells padding (0, 1)
	frame := baseStyle.GetHorizontalFrameSize() // border + padding + margin

	fixed, cols := 0, m.table.Columns()
	for _, c := range cols[1:] {
		fixed += c.Width
	}
	overhead := frame + len(cols)*cellPad

	cols[0].Width = max(total-overhead-fixed, 10) // 10 = minimum for the fluid column
	m.table.SetColumns(cols)
	m.table.SetWidth(total - frame)
}

func (m model) selectedTorrent() (*torrent.Torrent, bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.torrents) {
		return nil, false
	}
	return m.torrents[i], true
}

func (m model) toggleFocus() (tea.Model, tea.Cmd) {

	if m.table.Focused() {
		m.table.Blur()
		m.keys.inputFocused = true
		return m, m.input.Focus()
	}

	m.table.Focus()
	m.input.Blur()
	m.keys.inputFocused = false
	return m, nil
}
