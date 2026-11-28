package main

import (
	"cmp"
	"fmt"
	"slices"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/dustin/go-humanize"
)

type updateTorrentsMsg struct {
	torrents []*torrent.Torrent // sorted
	rows     []table.Row        // rows[i] belongs to torrents[i]
}

func updateTorrentsCmd(ses *torrent.Session) tea.Cmd {
	return func() tea.Msg {
		torrents := ses.ListTorrents()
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
