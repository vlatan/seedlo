package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

type errMsg error

func stopCmd(tor *torrent.Torrent) tea.Cmd {
	return func() tea.Msg {
		if err := tor.Stop(); err != nil {
			return errMsg(err)
		}
		return nil
	}
}
