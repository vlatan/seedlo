package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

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
