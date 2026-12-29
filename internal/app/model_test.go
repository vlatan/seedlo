package app

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/google/go-cmp/cmp"
	"github.com/vlatan/seedlo/internal/build"
)

func TestNewModelDependencies(t *testing.T) {
	tests := []struct {
		name    string
		nilDeps bool
	}{
		{"nil dependencies", true},
		{"provided dependencies", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ses *torrent.Session
			var cleanup func()
			calls := 0
			if !tt.nilDeps {
				ses = new(torrent.Session)
				cleanup = func() { calls++ }
			}

			m := newModel(ses, cleanup)
			if m.ses != ses {
				t.Errorf("ses matches argument = %v, want %v", m.ses == ses, true)
			}
			if got := m.cleanup == nil; got != tt.nilDeps {
				t.Errorf("cleanup is nil = %v, want %v", got, tt.nilDeps)
			}
			if m.cleanup != nil {
				m.cleanup()
				if got := calls; got != 1 {
					t.Errorf("cleanup calls = %v, want %v", got, 1)
				}
			}
		})
	}
}

func TestNewModelInitialState(t *testing.T) {
	m := newModel(nil, nil)

	if got := len(m.torrents); got != 0 {
		t.Errorf("len(torrents) = %v, want %v", got, 0)
	}
	if got := len(m.table.Rows()); got != 0 {
		t.Errorf("len(table.Rows()) = %v, want %v", got, 0)
	}
	if got := m.table.Cursor(); got != 0 {
		t.Errorf("table.Cursor() = %v, want %v", got, 0)
	}
	if m.table.Focused() {
		t.Errorf("table.Focused() = %v, want %v", m.table.Focused(), false)
	}
	if !m.input.Focused() {
		t.Errorf("input.Focused() = %v, want %v", m.input.Focused(), true)
	}
	if !m.keys.inputFocused {
		t.Errorf("keys.inputFocused = %v, want %v", m.keys.inputFocused, true)
	}
	if got := m.width; got != 0 {
		t.Errorf("width = %v, want %v", got, 0)
	}
	if got := m.height; got != 0 {
		t.Errorf("height = %v, want %v", got, 0)
	}
	if m.quitting {
		t.Errorf("quitting = %v, want %v", m.quitting, false)
	}
	if got := m.status; got != "" {
		t.Errorf("status = %v, want %v", got, "")
	}
	if got := m.statusID; got != 0 {
		t.Errorf("statusID = %v, want %v", got, 0)
	}
	if m.pending != nil {
		t.Errorf("pending is nil = %v, want %v", m.pending == nil, true)
	}
	if m.err != nil {
		t.Errorf("err is nil = %v, want %v", m.err == nil, true)
	}
	if !reflect.DeepEqual(m.keys, keys) {
		t.Errorf("keys match package keys = %v, want %v", false, true)
	}
	if !reflect.DeepEqual(m.help, help.New()) {
		t.Errorf("help matches help.New() = %v, want %v", false, true)
	}
	if got, want := m.version, build.Version(); got != want {
		t.Errorf("version = %v, want %v", got, want)
	}
}

func TestNewModelTable(t *testing.T) {
	m := newModel(nil, nil)

	wantCols := []table.Column{
		{Title: "Name", Width: 0},
		{Title: "Status", Width: 11},
		{Title: "Size", Width: 8},
		{Title: "Progress", Width: 8},
		{Title: "Peers", Width: 5},
		{Title: "Down Speed", Width: 10},
		{Title: "Up Speed", Width: 10},
		{Title: "ETA", Width: 7},
	}
	if diff := cmp.Diff(wantCols, m.table.Columns()); diff != "" {
		t.Errorf("columns mismatch (-want +got):\n%s", diff)
	}

	cols := slices.Clone(m.table.Columns())
	cols[0].Width = 20
	rows := []table.Row{
		{"book-a", "Stopped", "16 kB", "0.00%", "0", "0 B/s", "0 B/s", ""},
		{"book-b", "Seeding", "16 kB", "100.00%", "0", "0 B/s", "0 B/s", ""},
	}
	setup := func(tm *table.Model) {
		tm.SetColumns(slices.Clone(cols))
		tm.SetRows(rows)
		tm.SetCursor(1)
		tm.SetWidth(140)
	}

	styles := table.DefaultStyles()
	styles.Header = styles.Header.
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	styles.Selected = styles.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)

	ref := table.New()
	ref.SetStyles(styles)
	setup(&ref)
	setup(&m.table)

	got := m.table.View()
	want := ref.View()
	if !strings.Contains(got, "Status") || !strings.Contains(got, "book-a") {
		t.Fatalf("table view did not render header and rows: %q", got)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("table view mismatch (-want +got):\n%s", diff)
	}
}

func TestNewModelInput(t *testing.T) {
	m := newModel(nil, nil)

	const placeholder = "magnet link or .torrent filepath..."
	if got := m.input.Placeholder; got != placeholder {
		t.Errorf("input.Placeholder = %v, want %v", got, placeholder)
	}
	if got := m.input.CharLimit; got != 8192 {
		t.Errorf("input.CharLimit = %v, want %v", got, 8192)
	}
	if !m.input.Focused() {
		t.Errorf("input.Focused() = %v, want %v", m.input.Focused(), true)
	}

	m.input.SetValue(strings.Repeat("a", 8193))
	if got := len(m.input.Value()); got != 8192 {
		t.Errorf("input value length after overflow = %v, want %v", got, 8192)
	}
}

func TestNewModelSpinner(t *testing.T) {
	m := newModel(nil, nil)

	if !reflect.DeepEqual(m.spinner.Spinner, spinner.Ellipsis) {
		t.Errorf("spinner matches Ellipsis = %v, want %v", false, true)
	}
	if got, want := m.spinner.Style.GetForeground(), lipgloss.Color("205"); !reflect.DeepEqual(got, want) {
		t.Errorf("spinner foreground = %v, want %v", got, want)
	}
}

func TestModelInit(t *testing.T) {
	tests := []struct {
		name         string
		preExisting  bool
		addAfterInit bool
	}{
		{"empty session", false, false},
		{"existing torrent", true, false},
		{"torrent added after Init", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ses := newTestSession(t)
			var wantTor *torrent.Torrent
			if tt.preExisting {
				wantTor = addTestTorrent(t, ses, "book", testPieceLength)
			}

			m := newModel(ses, nil)
			cmd := m.Init()
			if cmd == nil {
				t.Fatal("Init() cmd = nil, want non-nil")
			}
			if got := len(m.torrents); got != 0 {
				t.Errorf("len(m.torrents) after Init() = %v, want %v", got, 0)
			}

			if tt.addAfterInit {
				wantTor = addTestTorrent(t, ses, "book", testPieceLength)
			}

			msg := cmd()
			batch, ok := msg.(tea.BatchMsg)
			if !ok {
				t.Fatalf("Init()() = %T, want tea.BatchMsg", msg)
			}
			if got := len(batch); got != 2 {
				t.Fatalf("len(batch) = %v, want %v", got, 2)
			}

			blinkCount, statsCount := 0, 0
			var statsMsg updateTorrentsMsg
			for i, c := range batch {
				if c == nil {
					t.Fatalf("batch[%d] = nil, want non-nil command", i)
				}
				res := c()
				switch {
				case reflect.DeepEqual(res, textinput.Blink()):
					blinkCount++
				default:
					if u, ok := res.(updateTorrentsMsg); ok {
						statsCount++
						statsMsg = u
					} else {
						t.Errorf("batch[%d]() = %T, want blink or updateTorrentsMsg", i, res)
					}
				}
			}

			if got := blinkCount; got != 1 {
				t.Errorf("blink command results = %v, want %v", got, 1)
			}
			if got := statsCount; got != 1 {
				t.Errorf("updateStats command results = %v, want %v", got, 1)
				return
			}

			wantCount := 0
			if wantTor != nil {
				wantCount = 1
			}
			if got := len(statsMsg.torrents); got != wantCount {
				t.Errorf("len(updateTorrentsMsg.torrents) = %v, want %v", got, wantCount)
			}
			if got := len(statsMsg.rows); got != wantCount {
				t.Errorf("len(updateTorrentsMsg.rows) = %v, want %v", got, wantCount)
			}
			if wantTor != nil && len(statsMsg.torrents) == 1 && len(statsMsg.rows) == 1 {
				if statsMsg.torrents[0] != wantTor {
					t.Errorf("torrent matches added torrent = %v, want %v", statsMsg.torrents[0] == wantTor, true)
				}
				wantRows := []table.Row{makeRow(wantTor)}
				if diff := cmp.Diff(wantRows, statsMsg.rows); diff != "" {
					t.Errorf("rows mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}
