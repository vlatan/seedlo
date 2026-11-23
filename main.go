package main

import (
	"fmt"
	"maps"
	"os"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	clog "github.com/cenkalti/log"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/dustin/go-humanize"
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

type model struct {
	session       *torrent.Session
	width, height int
	torrents      map[int]*torrent.Torrent
	rows          [][]string
	input         textinput.Model
	quitting      bool
	err           error
}

func makeRow(tor *torrent.Torrent) []string {

	s := tor.Stats()

	var eta string
	if s.ETA != nil {
		eta = s.ETA.String()
	}

	var progress float64
	if s.Bytes.Total > 0 {
		progress = (float64(s.Bytes.Completed) / float64(s.Bytes.Total)) * 100
	}

	completed := humanize.Bytes(uint64(max(0, s.Bytes.Completed)))
	download := humanize.Bytes(uint64(max(0, s.Speed.Download)))
	upload := humanize.Bytes(uint64(max(0, s.Speed.Upload)))

	return []string{
		s.Name,
		humanize.Bytes(uint64(max(0, s.Bytes.Total))),
		fmt.Sprintf("%s (%.2f%%)", completed, progress),
		s.Status.String(),
		fmt.Sprintf("%d", s.Peers.Total),
		fmt.Sprintf("%s/s", download),
		fmt.Sprintf("%s/s", upload),
		eta,
	}
}

type tickMsg time.Time
type rowsMsg [][]string

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func fetchRows(torrents map[int]*torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		rows := make([][]string, len(torrents))
		for key, tor := range torrents {
			rows[key] = makeRow(tor)
		}
		return rowsMsg(rows)
	}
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
	return tea.Batch(textinput.Blink, fetchRows(maps.Clone(m.torrents)))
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
			tor, err := m.session.AddURI(m.input.Value(), nil)
			if err != nil {
				return m, func() tea.Msg { return errMsg{err} }
			}
			m.torrents[len(m.torrents)] = tor
			m.input.Reset()
			return m, cmd
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		return m, fetchRows(maps.Clone(m.torrents))
	case rowsMsg:
		m.rows = msg
		return m, tick() // arm the next tick after rows update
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

func run() error {

	f, err := tea.LogToFile("log.out", "debug")
	if err != nil {
		return err
	}
	defer f.Close()

	cfg := torrent.DefaultConfig // don't pass a zero-value Config
	cfg.CustomLogHandler = clog.NewFileHandler(f)
	ses, err := torrent.NewSession(cfg)
	if err != nil {
		return err
	}
	defer ses.Close()

	m := initialModel(ses)
	_, err = tea.NewProgram(m).Run()

	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
