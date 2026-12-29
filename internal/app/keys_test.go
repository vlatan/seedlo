package app

import (
	"slices"
	"testing"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"github.com/google/go-cmp/cmp"
)

var cmpBinding = cmp.Comparer(func(a, b key.Binding) bool {
	return slices.Equal(a.Keys(), b.Keys()) && a.Help() == b.Help() && a.Enabled() == b.Enabled()
})

func testBinding(name string) key.Binding {
	return key.NewBinding(key.WithKeys(name), key.WithHelp(name, name))
}

func testKeyMap(inputFocused bool) keyMap {
	return keyMap{
		inputFocused: inputFocused,
		tableKeyMap: table.KeyMap{
			LineUp:       testBinding("lineUp"),
			LineDown:     testBinding("lineDown"),
			PageUp:       testBinding("pageUp"),
			PageDown:     testBinding("pageDown"),
			HalfPageUp:   testBinding("halfPageUp"),
			HalfPageDown: testBinding("halfPageDown"),
			GotoTop:      testBinding("gotoTop"),
			GotoBottom:   testBinding("gotoBottom"),
		},
		add:         testBinding("add"),
		clearBefore: testBinding("clearBefore"),
		clearAfter:  testBinding("clearAfter"),
		details:     testBinding("details"),
		stop:        testBinding("stop"),
		start:       testBinding("start"),
		remove:      testBinding("remove"),
		removeData:  testBinding("removeData"),
		approve:     testBinding("approve"),
		cancel:      testBinding("cancel"),
		toggleFocus: testBinding("toggleFocus"),
		help:        testBinding("help"),
		quit:        testBinding("quit"),
	}
}

func TestKeyMapShortHelp(t *testing.T) {
	tests := []struct {
		name         string
		inputFocused bool
	}{
		{"input focused", true},
		{"table focused", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := testKeyMap(tt.inputFocused)
			want := []key.Binding{k.add, k.toggleFocus, k.help, k.quit}
			if !tt.inputFocused {
				want = []key.Binding{
					k.tableKeyMap.LineUp, k.tableKeyMap.LineDown,
					k.toggleFocus, k.help, k.quit,
				}
			}
			if diff := cmp.Diff(want, k.ShortHelp(), cmpBinding); diff != "" {
				t.Errorf("ShortHelp() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestKeyMapFullHelp(t *testing.T) {
	tests := []struct {
		name         string
		inputFocused bool
	}{
		{"input focused", true},
		{"table focused", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := testKeyMap(tt.inputFocused)
			want := [][]key.Binding{
				{k.add, k.clearBefore},
				{k.clearAfter, k.toggleFocus},
				{k.help, k.quit},
			}
			if !tt.inputFocused {
				want = [][]key.Binding{
					{k.tableKeyMap.LineUp, k.tableKeyMap.LineDown, k.tableKeyMap.GotoTop, k.tableKeyMap.GotoBottom},
					{k.tableKeyMap.PageUp, k.tableKeyMap.PageDown, k.tableKeyMap.HalfPageUp, k.tableKeyMap.HalfPageDown},
					{k.details, k.stop, k.start, k.remove},
					{k.removeData, k.toggleFocus, k.help, k.quit},
				}
			}
			if diff := cmp.Diff(want, k.FullHelp(), cmpBinding); diff != "" {
				t.Errorf("FullHelp() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
