package app

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
)

type keyMap struct {
	tableKeyMap table.KeyMap
	add         key.Binding
	clearBefore key.Binding
	clearAfter  key.Binding
	details     key.Binding
	stop        key.Binding
	start       key.Binding
	remove      key.Binding
	removeData  key.Binding
	approve     key.Binding
	cancel      key.Binding
	toggleFocus key.Binding
	help        key.Binding
	quit        key.Binding

	inputFocused bool
}

func (k keyMap) ShortHelp() []key.Binding {
	if k.inputFocused {
		return []key.Binding{k.add, k.toggleFocus, k.help, k.quit}
	}
	return append(k.tableKeyMap.ShortHelp(), k.toggleFocus, k.help, k.quit)
}

func (k keyMap) FullHelp() [][]key.Binding {
	if k.inputFocused {
		return [][]key.Binding{
			{k.add, k.clearBefore},
			{k.clearAfter, k.toggleFocus},
			{k.help, k.quit},
		}
	}
	return append(
		k.tableKeyMap.FullHelp(),
		[]key.Binding{
			k.details, k.stop, k.start, k.remove,
		},
		[]key.Binding{
			k.removeData, k.toggleFocus, k.help, k.quit,
		},
	)
}

var keys = keyMap{
	inputFocused: true,
	tableKeyMap:  table.DefaultKeyMap(),
	add: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "add torrent"),
	),
	clearBefore: key.NewBinding(
		key.WithKeys("ctrl+u"),
		key.WithHelp("ctrl+u", "delete before cursor"),
	),
	clearAfter: key.NewBinding(
		key.WithKeys("ctrl+k"),
		key.WithHelp("ctrl+k", "delete after cursor"),
	),
	details: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "torrent details"),
	),
	stop: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "stop torrent"),
	),
	start: key.NewBinding(
		key.WithKeys("S"),
		key.WithHelp("S", "start torrent"),
	),
	remove: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "remove torrent"),
	),
	removeData: key.NewBinding(
		key.WithKeys("R"),
		key.WithHelp("R", "remove torrent+data"),
	),
	approve: key.NewBinding(
		key.WithKeys("y", "Y"),
	),
	cancel: key.NewBinding(
		key.WithKeys("n", "N", "ecs"),
	),
	toggleFocus: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "toggle focus"),
	),
	help: key.NewBinding(
		key.WithKeys("alt+h", "f1"),
		key.WithHelp("alt+h/f1", "toggle help"),
	),
	quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
}
