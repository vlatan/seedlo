package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/google/go-cmp/cmp"
)

func runeKey(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

func ctrlKey(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl}
}

func runUpdate(t *testing.T, m model, msg tea.Msg) (model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	got, ok := next.(model)
	if !ok {
		t.Fatalf("Update() = %T, want model", next)
	}
	return got, cmd
}

func assertCmdMsg(t *testing.T, cmd tea.Cmd, want tea.Msg) {
	t.Helper()
	if cmd == nil {
		t.Fatalf("cmd = nil, want %v", want)
	}
	if got := cmd(); got != want {
		t.Errorf("cmd() = %v, want %v", got, want)
	}
}

// pendingModel returns a model in the "confirm data deletion" state for tor.
func pendingModel(t *testing.T, name string) (model, *torrent.Session, *torrent.Torrent) {
	t.Helper()
	ses := newTestSession(t)
	tor := addTestTorrent(t, ses, name, testPieceLength)
	m := newModel(ses, nil)
	m.toggleFocus()
	m.torrents = []*torrent.Torrent{tor}
	m.table.SetRows([]table.Row{makeRow(tor)})
	m.pending = tor
	m.statusID = 3
	m.status = fmt.Sprintf("Delete %q and its files? [y/N]", truncate(name, 30)+"...")
	return m, ses, tor
}

func TestUpdatePendingApprove(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyPressMsg
	}{
		{"lowercase y", runeKey('y')},
		{"uppercase Y", runeKey('Y')},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, ses, tor := pendingModel(t, "book")

			got, cmd := runUpdate(t, m, tt.msg)
			assertCmdMsg(t, cmd, statusMsg{status: "Removed data: book"})
			if got.pending != nil {
				t.Errorf("pending = %v, want nil", got.pending)
			}
			if got.status != "" {
				t.Errorf("status = %q, want empty", got.status)
			}
			if got.statusID != 3 {
				t.Errorf("statusID = %v, want 3", got.statusID)
			}
			if ses.GetTorrent(tor.ID()) != nil {
				t.Error("torrent still in session")
			}
		})
	}
}

func TestUpdatePendingCancel(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyPressMsg
	}{
		{"lowercase n", runeKey('n')},
		{"uppercase N", runeKey('N')},
		{"esc", tea.KeyPressMsg{Code: tea.KeyEsc}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, ses, tor := pendingModel(t, "book")

			got, cmd := runUpdate(t, m, tt.msg)
			if cmd != nil {
				t.Errorf("cmd = %v, want nil", cmd)
			}
			if got.pending != nil {
				t.Errorf("pending = %v, want nil", got.pending)
			}
			if got.status != "" {
				t.Errorf("status = %q, want empty", got.status)
			}
			if ses.GetTorrent(tor.ID()) != tor {
				t.Errorf("torrent = %v, want kept %v", ses.GetTorrent(tor.ID()), tor)
			}
		})
	}
}

func TestUpdatePendingSwallowsKeys(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyPressMsg
	}{
		{"help", tea.KeyPressMsg{Code: tea.KeyF1}},
		{"toggle focus", tea.KeyPressMsg{Code: tea.KeyTab}},
		{"quit", ctrlKey('c')},
		{"down", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"enter", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"other", runeKey('x')},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _, tor := pendingModel(t, "book")
			before := m.status

			got, cmd := runUpdate(t, m, tt.msg)
			if cmd != nil {
				t.Errorf("cmd = %v, want nil", cmd)
			}
			if got.pending != tor {
				t.Errorf("pending = %v, want %v", got.pending, tor)
			}
			if got.status != before {
				t.Errorf("status = %q, want %q", got.status, before)
			}
			if got.quitting {
				t.Error("quitting = true, want false")
			}
			if got.help.ShowAll {
				t.Error("help.ShowAll = true, want false")
			}
			if !got.table.Focused() || got.input.Focused() {
				t.Error("focus changed while pending")
			}
			if got.table.Cursor() != 0 {
				t.Errorf("cursor = %v, want 0", got.table.Cursor())
			}
		})
	}
}

func TestUpdateHelpKey(t *testing.T) {
	tests := []struct {
		name    string
		showAll bool
		wantAll bool
	}{
		{"show all", false, true},
		{"compact", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.help.ShowAll = tt.showAll

			got, cmd := runUpdate(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
			if cmd != nil {
				t.Errorf("cmd = %v, want nil", cmd)
			}
			if got.help.ShowAll != tt.wantAll {
				t.Errorf("help.ShowAll = %v, want %v", got.help.ShowAll, tt.wantAll)
			}
		})
	}
}

func TestUpdateToggleFocusKey(t *testing.T) {
	tests := []struct {
		name        string
		fromTable   bool
		wantTable   bool
		wantInput   bool
		wantKeyFlag bool
		wantCmd     bool
	}{
		{"input to table", false, true, false, false, false},
		{"table to input", true, false, true, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.help.ShowAll = true
			if tt.fromTable {
				m.toggleFocus()
			}

			got, cmd := runUpdate(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
			if got.table.Focused() != tt.wantTable {
				t.Errorf("table.Focused() = %v, want %v", got.table.Focused(), tt.wantTable)
			}
			if got.input.Focused() != tt.wantInput {
				t.Errorf("input.Focused() = %v, want %v", got.input.Focused(), tt.wantInput)
			}
			if got.keys.inputFocused != tt.wantKeyFlag {
				t.Errorf("keys.inputFocused = %v, want %v", got.keys.inputFocused, tt.wantKeyFlag)
			}
			if got.help.ShowAll {
				t.Error("help.ShowAll = true, want false")
			}
			if (cmd != nil) != tt.wantCmd {
				t.Errorf("cmd != nil = %v, want %v", cmd != nil, tt.wantCmd)
			}
		})
	}
}

func TestUpdateQuitKey(t *testing.T) {
	tests := []struct {
		name     string
		quitting bool
		wantCmd  bool
	}{
		{"first quit", false, true},
		{"already quitting", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanupCalls := 0
			m := newModel(nil, func() { cleanupCalls++ })
			m.quitting = tt.quitting

			got, cmd := runUpdate(t, m, ctrlKey('c'))
			if !got.quitting {
				t.Error("quitting = false, want true")
			}
			if (cmd != nil) != tt.wantCmd {
				t.Fatalf("cmd != nil = %v, want %v", cmd != nil, tt.wantCmd)
			}
			if !tt.wantCmd {
				if cleanupCalls != 0 {
					t.Errorf("cleanup calls = %v, want 0", cleanupCalls)
				}
				return
			}

			batch, ok := cmd().(tea.BatchMsg)
			if !ok {
				t.Fatalf("cmd() = %T, want tea.BatchMsg", cmd())
			}
			if len(batch) != 2 {
				t.Fatalf("len(batch) = %v, want 2", len(batch))
			}
			spinnerMsgs, exitMsgs := 0, 0
			for _, c := range batch {
				switch c().(type) {
				case spinner.TickMsg:
					spinnerMsgs++
				case exitMsg:
					exitMsgs++
				}
			}
			if spinnerMsgs != 1 || exitMsgs != 1 {
				t.Errorf("batch messages: spinner=%d exit=%d, want 1 each", spinnerMsgs, exitMsgs)
			}
			if cleanupCalls != 1 {
				t.Errorf("cleanup calls = %v, want 1", cleanupCalls)
			}
		})
	}
}

func TestUpdateInputAddKey(t *testing.T) {
	tests := []struct {
		name        string
		toTable     bool
		wantMsg     tea.Msg
		wantTorrent int
	}{
		{"input focused", false, statusMsg{status: "Added: book", resetInput: true}, 1},
		{"table focused", true, nil, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ses := newTestSession(t)
			m := newModel(ses, nil)
			m.input.SetValue(writeTorrentFile(t, "book", testPieceLength))
			if tt.toTable {
				m.toggleFocus()
			}

			_, cmd := runUpdate(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
			if tt.wantMsg == nil {
				if cmd != nil {
					t.Errorf("cmd = %v, want nil", cmd)
				}
			} else {
				assertCmdMsg(t, cmd, tt.wantMsg)
			}
			if got := len(ses.ListTorrents()); got != tt.wantTorrent {
				t.Errorf("len(ListTorrents()) = %v, want %v", got, tt.wantTorrent)
			}
		})
	}
}

func TestUpdateTableActions(t *testing.T) {
	tests := []struct {
		name       string
		msg        tea.KeyPressMsg
		startTor   bool
		wantMsg    tea.Msg
		wantStatus string
		wantID     int
	}{
		{"stop", runeKey('s'), true, statusMsg{status: "Stopped: book"}, "", 0},
		{"start", runeKey('S'), false, statusMsg{status: "Started: book"}, "", 0},
		{"remove", runeKey('r'), false, statusMsg{status: "Removed: book"}, "", 0},
		{"remove data", runeKey('R'), false, nil, `Delete "book..." and its files? [y/N]`, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ses := newTestSession(t)
			tor := addTestTorrent(t, ses, "book", testPieceLength)
			if tt.startTor {
				if err := tor.Start(); err != nil {
					t.Fatal(err)
				}
			}
			m := newModel(ses, nil)
			m.toggleFocus()
			m.torrents = []*torrent.Torrent{tor}
			m.table.SetRows([]table.Row{makeRow(tor)})

			got, cmd := runUpdate(t, m, tt.msg)
			if tt.wantMsg == nil {
				if cmd != nil {
					t.Errorf("cmd = %v, want nil", cmd)
				}
			} else {
				assertCmdMsg(t, cmd, tt.wantMsg)
			}
			if tt.wantStatus != "" {
				if got.pending != tor {
					t.Errorf("pending = %v, want %v", got.pending, tor)
				}
				if got.status != tt.wantStatus {
					t.Errorf("status = %q, want %q", got.status, tt.wantStatus)
				}
				if got.statusID != tt.wantID {
					t.Errorf("statusID = %v, want %v", got.statusID, tt.wantID)
				}
			} else if got.pending != nil {
				t.Errorf("pending = %v, want nil", got.pending)
			}
		})
	}
}

func TestUpdateRemoveDataLongName(t *testing.T) {
	ses := newTestSession(t)
	name := strings.Repeat("a", 40)
	tor := addTestTorrent(t, ses, name, testPieceLength)
	m := newModel(ses, nil)
	m.toggleFocus()
	m.torrents = []*torrent.Torrent{tor}
	m.table.SetRows([]table.Row{makeRow(tor)})

	got, cmd := runUpdate(t, m, runeKey('R'))
	if cmd != nil {
		t.Errorf("cmd = %v, want nil", cmd)
	}
	want := `Delete "` + strings.Repeat("a", 30) + `..." and its files? [y/N]`
	if got.status != want {
		t.Errorf("status = %q, want %q", got.status, want)
	}
	if got.statusID != 1 {
		t.Errorf("statusID = %v, want 1", got.statusID)
	}
}

func TestUpdateTableActionGuards(t *testing.T) {
	tests := []struct {
		name      string
		msg       tea.KeyPressMsg
		tableRows bool
		toTable   bool
	}{
		{"input focused", runeKey('s'), true, false},
		{"no torrents", runeKey('s'), false, true},
		{"no selection", runeKey('R'), true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ses := newTestSession(t)
			tor := addTestTorrent(t, ses, "book", testPieceLength)
			m := newModel(ses, nil)
			if tt.tableRows {
				m.torrents = []*torrent.Torrent{tor}
				m.table.SetRows([]table.Row{makeRow(tor), {"other"}})
			}
			if tt.toTable {
				m.toggleFocus()
			}
			if tt.name == "no selection" {
				m.table.SetCursor(1) // past len(m.torrents), allowed by the second row
			}

			got, cmd := runUpdate(t, m, tt.msg)
			if tt.name == "input focused" {
				if got.input.Value() != "s" {
					t.Errorf("input.Value() = %q, want %q", got.input.Value(), "s")
				}
			} else if cmd != nil {
				t.Errorf("cmd = %v, want nil", cmd)
			}
			if got.pending != nil {
				t.Errorf("pending = %v, want nil", got.pending)
			}
			if got.status != "" {
				t.Errorf("status = %q, want empty", got.status)
			}
			if ses.GetTorrent(tor.ID()) != tor {
				t.Error("torrent was modified")
			}
		})
	}
}

func TestUpdateWindowSize(t *testing.T) {
	tests := []struct {
		name string
		w, h int
	}{
		{"large", 200, 60},
		{"normal", 120, 40},
		{"small", 20, 10},
		{"zero", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, cmd := runUpdate(t, newModel(nil, nil), tea.WindowSizeMsg{Width: tt.w, Height: tt.h})
			if cmd != nil {
				t.Errorf("cmd = %v, want nil", cmd)
			}
			want := newModel(nil, nil)
			want.resizeElems(tt.w, tt.h)

			checks := []struct {
				name string
				got  int
				want int
			}{
				{"width", got.width, want.width},
				{"height", got.height, want.height},
				{"table width", got.table.Width(), want.table.Width()},
				{"table height", got.table.Height(), want.table.Height()},
				{"help width", got.help.Width(), want.help.Width()},
				{"input width", got.input.Width(), want.input.Width()},
			}
			for _, c := range checks {
				if c.got != c.want {
					t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
				}
			}
		})
	}
}

func TestUpdateTick(t *testing.T) {
	tests := []struct {
		name     string
		quitting bool
		wantCmd  bool
	}{
		{"active", false, true},
		{"quitting", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ses := newTestSession(t)
			tor := addTestTorrent(t, ses, "book", testPieceLength)
			m := newModel(ses, nil)
			m.quitting = tt.quitting

			_, cmd := runUpdate(t, m, tickMsg(time.Now()))
			if !tt.wantCmd {
				if cmd != nil {
					t.Errorf("cmd = %v, want nil", cmd)
				}
				return
			}
			if cmd == nil {
				t.Fatal("cmd = nil, want updateStats command")
			}
			msg, ok := cmd().(updateTorrentsMsg)
			if !ok {
				t.Fatalf("cmd() = %T, want updateTorrentsMsg", cmd())
			}
			if len(msg.torrents) != 1 || msg.torrents[0] != tor {
				t.Errorf("torrents = %v, want [%v]", msg.torrents, tor)
			}
			if want := []table.Row{makeRow(tor)}; cmp.Diff(want, msg.rows) != "" {
				t.Errorf("rows mismatch (-want +got):\n%s", cmp.Diff(want, msg.rows))
			}
		})
	}
}

func TestUpdateSpinnerTick(t *testing.T) {
	m := newModel(nil, nil)
	msg := m.spinner.Tick()

	got, cmd := runUpdate(t, m, msg)
	if cmd == nil {
		t.Error("cmd = nil, want non-nil")
	}
	if got.spinner.View() == m.spinner.View() {
		t.Errorf("spinner view = %q, want changed frame", got.spinner.View())
	}
}

func TestUpdateUpdateTorrents(t *testing.T) {
	tor := &torrent.Torrent{}
	rows := []table.Row{{"book", "Stopped", "16 kB", "0.00%", "0", "0 B/s", "0 B/s", ""}}

	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		m := newModel(nil, nil)

		got, cmd := runUpdate(t, m, updateTorrentsMsg{torrents: []*torrent.Torrent{tor}, rows: rows})
		if len(got.torrents) != 1 || got.torrents[0] != tor {
			t.Errorf("torrents = %v, want [%v]", got.torrents, tor)
		}
		if diff := cmp.Diff(rows, got.table.Rows()); diff != "" {
			t.Errorf("rows mismatch (-want +got):\n%s", diff)
		}
		assertCmdMsg(t, cmd, tickMsg(start.Add(time.Second)))
	})
}

func TestUpdateStatusMsg(t *testing.T) {
	tests := []struct {
		name       string
		resetInput bool
		wantInput  string
	}{
		{"keep input", false, "magnet:?"},
		{"reset input", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m := newModel(nil, nil)
				m.err = errors.New("boom")
				m.input.SetValue("magnet:?")

				got, cmd := runUpdate(t, m, statusMsg{status: "Added: book", resetInput: tt.resetInput})
				if got.err != nil {
					t.Errorf("err = %v, want nil", got.err)
				}
				if got.input.Value() != tt.wantInput {
					t.Errorf("input.Value() = %q, want %q", got.input.Value(), tt.wantInput)
				}
				if got.status != "Added: book" || got.statusID != 1 {
					t.Errorf("status = %q, statusID = %v; want %q, 1", got.status, got.statusID, "Added: book")
				}
				assertCmdMsg(t, cmd, clearStatusMsg{id: 1})
			})
		})
	}
}

func TestUpdateClearStatus(t *testing.T) {
	tests := []struct {
		name       string
		id         int
		wantStatus string
	}{
		{"matching id", 3, ""},
		{"stale id", 2, "busy"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.status = "busy"
			m.statusID = 3

			got, cmd := runUpdate(t, m, clearStatusMsg{id: tt.id})
			if cmd != nil {
				t.Errorf("cmd = %v, want nil", cmd)
			}
			if got.status != tt.wantStatus {
				t.Errorf("status = %q, want %q", got.status, tt.wantStatus)
			}
		})
	}
}

func TestUpdateErrMsg(t *testing.T) {
	m := newModel(nil, nil)
	m.status = "busy"
	wantErr := errMsg{err: errors.New("boom")}

	got, cmd := runUpdate(t, m, wantErr)
	if cmd != nil {
		t.Errorf("cmd = %v, want nil", cmd)
	}
	if got.err != wantErr {
		t.Errorf("err = %v, want %v", got.err, wantErr)
	}
	if got.status != "" {
		t.Errorf("status = %q, want empty", got.status)
	}
}

func TestUpdateExitMsg(t *testing.T) {
	got, cmd := runUpdate(t, newModel(nil, nil), exitMsg{})
	if got.quitting {
		t.Error("quitting = true, want false")
	}
	assertCmdMsg(t, cmd, tea.Quit())
}

func TestUpdatePassThrough(t *testing.T) {
	tests := []struct {
		name      string
		msg       tea.KeyPressMsg
		toTable   bool
		wantCur   int
		wantInput string
		wantCmd   bool
	}{
		{"table cursor", tea.KeyPressMsg{Code: tea.KeyDown}, true, 1, "", false},
		{"input text", runeKey('a'), false, 0, "a", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.table.SetRows([]table.Row{{"first"}, {"second"}})
			if tt.toTable {
				m.toggleFocus()
			}

			got, cmd := runUpdate(t, m, tt.msg)
			if got.table.Cursor() != tt.wantCur {
				t.Errorf("cursor = %v, want %v", got.table.Cursor(), tt.wantCur)
			}
			if got.input.Value() != tt.wantInput {
				t.Errorf("input.Value() = %q, want %q", got.input.Value(), tt.wantInput)
			}
			if (cmd != nil) != tt.wantCmd {
				t.Errorf("cmd != nil = %v, want %v", cmd != nil, tt.wantCmd)
			}
		})
	}
}
