package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	clog "github.com/cenkalti/log"
	"github.com/cenkalti/rain/v2/torrent"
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

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

type model struct {
	session  *torrent.Session
	width    int
	height   int
	rows     [][]string
	torrents map[int]*torrent.Torrent
	input    textinput.Model
	quitting bool
	err      error
}

func initialModel(ses *torrent.Session) model {

	m := model{
		session:  ses,
		torrents: make(map[int]*torrent.Torrent),
	}

	for i, tor := range m.session.ListTorrents() {
		m.torrents[i] = tor
		s := tor.Stats()
		completed := fmt.Sprintf("%d", s.Bytes.Completed)
		peers := fmt.Sprintf("%d", s.Peers.Total)
		m.rows = append(m.rows, []string{s.Name, s.Status.String(), completed, peers})
	}

	ti := textinput.New()
	ti.Placeholder = "magnet link ..."
	ti.Focus()
	ti.CharLimit = 1024

	m.input = ti
	m.width = 150

	return m
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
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

			m.torrents[len(m.rows)] = tor
			s := tor.Stats()
			completed := fmt.Sprintf("%d", s.Bytes.Completed)
			peers := fmt.Sprintf("%d", s.Peers.Total)
			m.rows = append(m.rows, []string{s.Name, s.Status.String(), completed, peers})
			m.input.Reset()
			return m, cmd
		}
	case tea.WindowSizeMsg:
		m.width, m.height = min(m.width, msg.Width), msg.Height-2
	case errMsg:
		m.err = msg
		return m, cmd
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
			Headers("NAME", "STATUS", "SIZE", "DOWNLOADED", "PEERS").
			Rows(m.rows...).
			Wrap(true).
			Render()

		if len(str) > 0 {
			str += "\n"
		}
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

	if m.err != nil {
		msg := "\n" + m.err.Error()
		str += lipgloss.NewStyle().SetString(msg).Foreground(lipgloss.Red).Render()
		m.err = nil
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
