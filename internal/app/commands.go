package app

import (
	"cmp"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/dustin/go-humanize"
)

type exitMsg struct{}
type tickMsg time.Time
type clearStatusMsg struct{ id int }

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

type statusMsg struct {
	status     string
	resetInput bool
}

func (s statusMsg) String() string { return s.status }

type updateTorrentsMsg struct {
	torrents []*torrent.Torrent // sorted
	rows     []table.Row        // rows[i] belongs to torrents[i]
}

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

func stopCmd(tor *torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		if err := tor.Stop(); err != nil {
			return errMsg{err}
		}
		return statusMsg{status: "Stopped: " + tor.Name()}
	}
}

func startCmd(tor *torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		if err := tor.Start(); err != nil {
			return errMsg{err}
		}
		return statusMsg{status: "Started: " + tor.Name()}
	}
}

func (m model) removeCmd(tor *torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		if err := m.ses.RemoveTorrent(tor.ID(), true); err != nil {
			return errMsg{err}
		}
		return statusMsg{status: "Removed: " + tor.Name()}
	}
}

func (m model) removeDataCmd() tea.Cmd {
	return func() tea.Msg {
		if err := m.ses.RemoveTorrent(m.pending.ID(), false); err != nil {
			return errMsg{err}
		}
		return statusMsg{status: "Removed data: " + m.pending.Name()}
	}
}

func (m model) addCmd() tea.Msg {
	tor, duplicate, err := addURI(m.ses, m.input.Value())
	if err != nil {
		return errMsg{err}
	}
	if duplicate {
		return statusMsg{"Already added: " + tor.Name(), true}
	}

	return statusMsg{"Added: " + tor.Name(), true}
}

func addURI(ses *torrent.Session, uri string) (*torrent.Torrent, bool, error) {

	var err error
	var tor *torrent.Torrent
	uri = strings.TrimSpace(uri)
	cfg := &torrent.AddTorrentOptions{Stopped: true}

	switch {
	case strings.HasPrefix(strings.ToLower(uri), "magnet:?"):
		tor, err = ses.AddURI(uri, cfg)
	default:
		var file *os.File
		// #nosec G304 -- path entered by the local user; no privilege boundary
		file, err = os.Open(uri)
		if err != nil {
			return nil, false, err
		}
		defer file.Close()
		tor, err = ses.AddTorrent(file, cfg)
	}

	if err != nil {
		return nil, false, err
	}

	for _, other := range ses.ListTorrents() {
		if other.ID() != tor.ID() && other.InfoHash() == tor.InfoHash() {
			if err := ses.RemoveTorrent(tor.ID(), false); err != nil {
				slog.Error(
					"failed to remove duplicate torrent",
					"error", err,
				)
			}
			return other, true, nil
		}
	}

	if err := tor.Start(); err != nil {
		slog.Error(
			"failed to start torrent",
			"error", err,
		)
	}

	return tor, false, nil
}

func (m model) updateTorrentsCmd() tea.Cmd {
	return func() tea.Msg {
		torrents := m.ses.ListTorrents()
		slices.SortFunc(torrents, func(a, b *torrent.Torrent) int {
			return cmp.Or(
				a.AddedAt().Compare(b.AddedAt()),
				cmp.Compare(a.ID(), b.ID()), // tie-break so the order never flips
			)
		})

		rows := make([]table.Row, len(torrents))
		for i, tor := range torrents {
			rows[i] = makeRow(tor)
		}
		return updateTorrentsMsg{torrents, rows}
	}
}

func makeRow(tor *torrent.Torrent) []string {

	s := tor.Stats()

	var eta string
	if s.ETA != nil {
		eta = s.ETA.String()
	}

	var progress float64
	if s.Bytes.Total > 0 {
		progress = float64(s.Bytes.Completed) / float64(s.Bytes.Total) * 100
	}

	download := humanize.IBytes(uint64(max(0, s.Speed.Download)))
	upload := humanize.IBytes(uint64(max(0, s.Speed.Upload)))

	return []string{
		s.Name,
		s.Status.String(),
		humanize.Bytes(uint64(max(0, s.Bytes.Total))),
		fmt.Sprintf("%.2f%%", progress),
		fmt.Sprintf("%d", s.Peers.Total),
		fmt.Sprintf("%s/s", download),
		fmt.Sprintf("%s/s", upload),
		eta,
	}
}

// toggleFocus changes the focus from input to table and vice versa.
func (m *model) toggleFocus() tea.Cmd {
	if m.table.Focused() {
		m.table.Blur()
		m.keys.inputFocused = true
		return m.input.Focus()
	}
	m.table.Focus()
	m.input.Blur()
	m.keys.inputFocused = false
	return nil
}

// flashStatus shows a message and schedules its own clear.
func (m *model) flashStatus(s string, d time.Duration) tea.Cmd {
	m.statusID++
	m.status = s
	return tea.Tick(d, func(time.Time) tea.Msg {
		return clearStatusMsg{id: m.statusID}
	})
}
