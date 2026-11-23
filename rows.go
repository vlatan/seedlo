package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/dustin/go-humanize"
)

type rowsMsg [][]string

func fetchRowsCmd(torrents map[int]*torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		rows := make([][]string, len(torrents))
		for key, tor := range torrents {
			rows[key] = makeRow(tor)
		}
		return rowsMsg(rows)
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
