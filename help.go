package main

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
)

type keyMap struct {
	tableKeyMap    table.KeyMap
	addTorrent     key.Binding
	detailsTorrent key.Binding
	stopTorrent    key.Binding
	startTorrent   key.Binding
	delTorrent     key.Binding
	delTorData     key.Binding
	toggleFocus    key.Binding
	help           key.Binding
	quit           key.Binding

	inputFocused bool
}

func (k keyMap) ShortHelp() []key.Binding {
	if k.inputFocused {
		return []key.Binding{k.addTorrent, k.toggleFocus, k.quit}
	}
	return append(k.tableKeyMap.ShortHelp(), k.toggleFocus, k.help, k.quit)
}

func (k keyMap) FullHelp() [][]key.Binding {
	if k.inputFocused {
		return [][]key.Binding{{k.addTorrent, k.toggleFocus, k.quit}}
	}
	return append(
		k.tableKeyMap.FullHelp(),
		[]key.Binding{
			k.detailsTorrent, k.stopTorrent, k.startTorrent, k.delTorrent,
		},
		[]key.Binding{
			k.delTorData, k.toggleFocus, k.help, k.quit,
		},
	)
}

var keys = keyMap{
	inputFocused: true,
	tableKeyMap:  table.DefaultKeyMap(),
	addTorrent: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "add torrent"),
	),
	detailsTorrent: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "torrent details"),
	),
	stopTorrent: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "stop torrent"),
	),
	startTorrent: key.NewBinding(
		key.WithKeys("S"),
		key.WithHelp("S", "start torrent"),
	),
	delTorrent: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "delete torrent"),
	),
	delTorData: key.NewBinding(
		key.WithKeys("X"),
		key.WithHelp("X", "delete torrent+data"),
	),
	toggleFocus: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "toggle focus"),
	),
	help: key.NewBinding(
		key.WithKeys("ctrl+h"),
		key.WithHelp("ctrl+h", "toggle help"),
	),
	quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
}
