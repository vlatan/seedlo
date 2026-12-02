package app

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/vlatan/seedlo/internal/build"
)

type model struct {
	ses           *torrent.Session
	torrents      []*torrent.Torrent
	width, height int
	table         table.Model
	input         textinput.Model
	spinner       spinner.Model
	quitting      bool
	status        string
	statusID      int
	pending       *torrent.Torrent
	err           error
	keys          keyMap
	help          help.Model
	version       string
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
	ti.Placeholder = "magnet link or .torrent filepath..."
	ti.Focus()
	ti.CharLimit = 8192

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
		version: build.Version(),
		cleanup: cleanup,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.updateStats())
}
