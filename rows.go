package main

import (
	"fmt"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/dustin/go-humanize"
)

type rowsUpdateMsg []table.Row

func fetchRowsCmd(torrents map[int]*torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		rows := make([]table.Row, len(torrents))
		for key, tor := range torrents {
			rows[key] = makeRow(tor)
		}
		return rowsUpdateMsg(rows)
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
