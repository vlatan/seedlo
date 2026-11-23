package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

type addURIMsg struct {
	tor       *torrent.Torrent
	duplicate bool
	err       error
}

func addURICmd(ses *torrent.Session, uri string) tea.Cmd {
	return func() tea.Msg {
		tor, duplicate, err := addURI(ses, uri)
		return addURIMsg{tor, duplicate, err}
	}
}

func addURI(ses *torrent.Session, uri string) (*torrent.Torrent, bool, error) {

	tor, err := ses.AddURI(uri, &torrent.AddTorrentOptions{Stopped: true})
	if err != nil {
		return nil, false, err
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
