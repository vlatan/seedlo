package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

type exitMsg struct{}
type tickMsg time.Time
type errMsg struct{ err error }
type statusMsg struct {
	status     string
	resetInput bool
}

func (e errMsg) Error() string     { return e.err.Error() }
func (s statusMsg) String() string { return s.status }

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

func removeCmd(ses *torrent.Session, tor *torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		if err := ses.RemoveTorrent(tor.ID(), true); err != nil {
			return errMsg{err}
		}
		return statusMsg{status: "Removed: " + tor.Name()}
	}
}

func removeDataCmd(ses *torrent.Session, tor *torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		if err := ses.RemoveTorrent(tor.ID(), false); err != nil {
			return errMsg{err}
		}
		return statusMsg{status: "Removed data: " + tor.Name()}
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
	case strings.EqualFold(filepath.Ext(uri), ".torrent"):
		file, err := os.Open(uri)
		if err != nil {
			return nil, false, err
		}
		defer file.Close()
		tor, err = ses.AddTorrent(file, cfg)
	default:
		tor, err = ses.AddURI(uri, cfg)
		if err != nil {
			return nil, false, err
		}
	}

	for _, other := range ses.ListTorrents() {
		if other.ID() != tor.ID() && other.InfoHash() == tor.InfoHash() {
			_ = ses.RemoveTorrent(tor.ID(), false)
			return other, true, nil
		}
	}

	tor.Start()
	return tor, false, nil
}
