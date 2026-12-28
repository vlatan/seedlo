package app

import (
	"testing"

	"charm.land/bubbles/v2/table"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/google/go-cmp/cmp"
)

func TestResizeTable(t *testing.T) {

	frame := baseStyle.GetHorizontalFrameSize()
	initial := newModel(nil, nil).table.Columns()
	fixed, overhead := 0, frame+len(initial)*2
	for _, c := range initial[1:] {
		fixed += c.Width
	}

	tests := []struct {
		name  string
		total int
	}{
		{"wide", 200},
		{"normal", 100},
		{"min threshold", 87},
		{"clamped", 40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.resizeTable(tt.total)

			cols := m.table.Columns()
			if want := max(tt.total-overhead-fixed, 10); cols[0].Width != want {
				t.Errorf("fluid column width = %v, want %v", cols[0].Width, want)
			}
			if want := tt.total - frame; m.table.Width() != want {
				t.Errorf("table width = %v, want %v", m.table.Width(), want)
			}
			if diff := cmp.Diff(initial[1:], cols[1:]); diff != "" {
				t.Errorf("fixed columns changed (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResizeTable_Repeat(t *testing.T) {

	initial := newModel(nil, nil).table.Columns()
	m := newModel(nil, nil)
	m.resizeTable(200)
	m.resizeTable(40)

	cols := m.table.Columns()
	if cols[0].Width != 10 {
		t.Errorf("fluid column width = %v, want %v", cols[0].Width, 10)
	}
	if diff := cmp.Diff(initial[1:], cols[1:]); diff != "" {
		t.Errorf("fixed columns changed (-want +got):\n%s", diff)
	}
}

func TestSelected(t *testing.T) {

	t1, t2, t3 := &torrent.Torrent{}, &torrent.Torrent{}, &torrent.Torrent{}
	three := []*torrent.Torrent{t1, t2, t3}
	rows := make([]table.Row, 3)

	tests := []struct {
		name     string
		cursor   int
		torrents []*torrent.Torrent
		want     *torrent.Torrent
		wantOK   bool
	}{
		{"no torrents", 0, nil, nil, false},
		{"first", 0, three, t1, true},
		{"middle", 1, three, t2, true},
		{"last", 2, three, t3, true},
		{"cursor past torrents", 2, three[:1], nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.table.SetRows(rows)
			m.table.SetCursor(tt.cursor)
			m.torrents = tt.torrents

			got, ok := m.selected()
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("selected() = (%p, %v), want (%p, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestTruncate(t *testing.T) {

	tests := []struct {
		name   string
		s      string
		length int
		want   string
	}{
		{"longer than input", "short", 10, "short"},
		{"longer keeps trailing space", "padded  ", 10, "padded  "},
		{"exact length", "abc", 3, "abc"},
		{"exact length trims", "abc ", 4, "abc"},
		{"cut", "abcdef", 3, "abc"},
		{"cut at space then trim", "abc def", 4, "abc"},
		{"trim both sides", "  hello", 4, "he"},
		{"zero length", "abc", 0, ""},
		{"negative length", "abc", -1, ""},
		{"empty input", "", 5, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := truncate(tt.s, tt.length); got != tt.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tt.s, tt.length, got, tt.want)
			}
		})
	}
}

func TestResizeElems(t *testing.T) {

	frame := baseStyle.GetHorizontalFrameSize()
	const headerHeight = 2 // newModel header has a rounded bottom border

	tests := []struct {
		name string
		w, h int
	}{
		{"large, caps hit", 200, 60},
		{"normal", 120, 40},
		{"height cap not hit", 80, 12},
		{"small", 20, 10},
		{"zero", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.resizeElems(tt.w, tt.h)

			tw := min(maxTableWidth, tt.w-6)
			th := min(maxTableHeight, tt.h-6)

			checks := []struct {
				name string
				got  int
				want int
			}{
				{"width", m.width, tt.w},
				{"height", m.height, tt.h},
				{"table height", m.table.Height(), th - headerHeight},
				{"table width", m.table.Width(), tw - frame},
				{"help width", m.help.Width(), tw},
				{"input width", m.input.Width(), max(tw-6, 1)},
			}

			for _, c := range checks {
				if c.got != c.want {
					t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
				}
			}
		})
	}
}
