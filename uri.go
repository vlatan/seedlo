package main

import (
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

func (m model) addURICmd() tea.Msg {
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
