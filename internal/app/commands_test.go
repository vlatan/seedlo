package app

import (
	// #nosec G505 -- SHA-1 is part of the BitTorrent metainfo format; test data only
	"crypto/sha1"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"charm.land/bubbles/v2/table"
	"github.com/cenkalti/rain/v2/storage"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/google/go-cmp/cmp"
)

const testPieceLength = 16384

func testSessionConfig(t *testing.T) torrent.Config {
	t.Helper()
	dir := t.TempDir()
	cfg := torrent.DefaultConfig
	cfg.Database = filepath.Join(dir, "session.db")
	cfg.DataDir = filepath.Join(dir, "data")
	cfg.DHTEnabled = false
	cfg.PEXEnabled = false
	cfg.RPCEnabled = false
	cfg.Host = "127.0.0.1"
	return cfg
}

func startTestSession(t *testing.T, cfg torrent.Config) *torrent.Session {
	t.Helper()
	ses, err := torrent.NewSession(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := ses.Close(); err != nil {
			t.Error(err)
		}
	})
	return ses
}

func newTestSession(t *testing.T) *torrent.Session {
	t.Helper()
	return startTestSession(t, testSessionConfig(t))
}

// writeTorrentFile creates a valid single-file .torrent with the given name and
// total length, filled with zero bytes.
func writeTorrentFile(t *testing.T, name string, length int64) string {
	t.Helper()
	numPieces := (length + testPieceLength - 1) / testPieceLength
	// #nosec G401 -- piece hashes are SHA-1 by BitTorrent protocol; not used for security
	pieceHash := sha1.Sum(make([]byte, testPieceLength))
	pieces := make([]byte, 0, int(numPieces)*sha1.Size)
	for range numPieces {
		pieces = append(pieces, pieceHash[:]...)
	}

	var info []byte
	info = append(info, fmt.Sprintf(
		"d6:lengthi%de4:name%d:%s12:piece lengthi%de6:pieces%d:",
		length, len(name), name, testPieceLength, len(pieces),
	)...)
	info = append(info, pieces...)
	info = append(info, 'e')

	meta := append([]byte("d4:info"), info...)
	meta = append(meta, 'e')

	path := filepath.Join(t.TempDir(), name+".torrent")
	if err := os.WriteFile(path, meta, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func addTestTorrent(t *testing.T, ses *torrent.Session, name string, length int64) *torrent.Torrent {
	t.Helper()
	return addStoppedTorrentFile(t, ses, writeTorrentFile(t, name, length))
}

func addStoppedTorrentFile(t *testing.T, ses *torrent.Session, path string) *torrent.Torrent {
	t.Helper()
	f, err := os.Open(path) // #nosec G304 -- path is a test-created .torrent file in a temp dir
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	tor, err := ses.AddTorrent(f, &torrent.AddTorrentOptions{Stopped: true})
	if err != nil {
		t.Fatal(err)
	}
	return tor
}

func TestMsgStringers(t *testing.T) {
	if got := (errMsg{errors.New("boom")}).Error(); got != "boom" {
		t.Errorf("errMsg.Error() = %q, want %q", got, "boom")
	}
	if got := (statusMsg{status: "Added: book"}).String(); got != "Added: book" {
		t.Errorf("statusMsg.String() = %q, want %q", got, "Added: book")
	}
}

func TestExit(t *testing.T) {
	tests := []struct {
		name    string
		cleanup bool
	}{
		{"nil cleanup", false},
		{"calls cleanup", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			m := newModel(nil, nil)
			if tt.cleanup {
				m.cleanup = func() { called = true }
			}

			if got := m.exit(); got != (exitMsg{}) {
				t.Errorf("exit() = %T, want exitMsg", got)
			}
			if called != tt.cleanup {
				t.Errorf("cleanup called = %v, want %v", called, tt.cleanup)
			}
		})
	}
}

func TestTick(t *testing.T) {
	before := time.Now()
	msg := tick()()
	after := time.Now()

	got, ok := msg.(tickMsg)
	if !ok {
		t.Fatalf("tick()() = %T, want tickMsg", msg)
	}
	ts := time.Time(got)
	if ts.Before(before) || ts.After(after) {
		t.Errorf("tick time = %v, want between %v and %v", ts, before, after)
	}
}

func TestAddURI_File(t *testing.T) {
	path := writeTorrentFile(t, "book", testPieceLength)

	tests := []struct {
		name string
		uri  string
	}{
		{"path", path},
		{"padded path", "  " + path + "  "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ses := newTestSession(t)
			tor, duplicate, err := addURI(ses, tt.uri)
			if err != nil {
				t.Fatalf("addURI(%q): %v", tt.uri, err)
			}
			if duplicate {
				t.Fatalf("addURI(%q) = duplicate, want false", tt.uri)
			}
			if got := tor.Name(); got != "book" {
				t.Errorf("tor.Name() = %q, want %q", got, "book")
			}
			if got := len(ses.ListTorrents()); got != 1 {
				t.Errorf("ListTorrents() = %d, want 1", got)
			}
		})
	}
}

func TestAddURI_Duplicate(t *testing.T) {
	ses := newTestSession(t)
	path := writeTorrentFile(t, "book", testPieceLength)
	first, _, err := addURI(ses, path)
	if err != nil {
		t.Fatal(err)
	}

	got, duplicate, err := addURI(ses, path)
	if err != nil {
		t.Fatalf("addURI: %v", err)
	}
	if !duplicate {
		t.Error("duplicate = false, want true")
	}
	if got.ID() != first.ID() {
		t.Errorf("ID = %q, want existing %q", got.ID(), first.ID())
	}
	if all := ses.ListTorrents(); len(all) != 1 || all[0].ID() != first.ID() {
		t.Errorf("ListTorrents() = %v, want only %q", all, first.ID())
	}
}

func TestAddURI_Magnet(t *testing.T) {
	ses := newTestSession(t)
	const hash = "4242e334070406956b87c25f7c36251d32743461"
	uri := "  MAGNET:?xt=urn:btih:" + hash + "&dn=FromMagnet  "

	got, duplicate, err := addURI(ses, uri)
	if err != nil {
		t.Fatalf("addURI: %v", err)
	}
	if duplicate {
		t.Error("duplicate = true, want false")
	}
	if want := "FromMagnet"; got.Name() != want {
		t.Errorf("Name() = %q, want %q", got.Name(), want)
	}
	if got.InfoHash().String() != hash {
		t.Errorf("InfoHash() = %q, want %q", got.InfoHash(), hash)
	}
}

func TestAddURI_DuplicateMagnet(t *testing.T) {
	ses := newTestSession(t)
	path := writeTorrentFile(t, "book", testPieceLength)
	first, _, err := addURI(ses, path)
	if err != nil {
		t.Fatal(err)
	}

	uri := "magnet:?xt=urn:btih:" + first.InfoHash().String() + "&dn=MagnetCopy"
	got, duplicate, err := addURI(ses, uri)
	if err != nil {
		t.Fatalf("addURI: %v", err)
	}
	if !duplicate {
		t.Error("duplicate = false, want true")
	}
	if got.ID() != first.ID() || got.Name() != "book" {
		t.Errorf("got (%q, %q), want existing (%q, %q)", got.ID(), got.Name(), first.ID(), "book")
	}
	if all := ses.ListTorrents(); len(all) != 1 || all[0].ID() != first.ID() {
		t.Errorf("ListTorrents() = %v, want only %q", all, first.ID())
	}
}

func TestAddURI_Errors(t *testing.T) {
	dir := t.TempDir()
	badFile := filepath.Join(dir, "invalid.torrent")
	if err := os.WriteFile(badFile, []byte("not bencode"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		uri  string
	}{
		{"missing file", filepath.Join(dir, "nope.torrent")},
		{"invalid file", badFile},
		{"invalid magnet", "magnet:?xt=urn:btih:short"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ses := newTestSession(t)
			got, duplicate, err := addURI(ses, tt.uri)
			if err == nil {
				t.Fatalf("addURI(%q) = (%v, %v, nil), want error", tt.uri, got, duplicate)
			}
			if got != nil || duplicate {
				t.Errorf("addURI(%q) = (%v, %v), want (nil, false)", tt.uri, got, duplicate)
			}
			if all := ses.ListTorrents(); len(all) != 0 {
				t.Errorf("ListTorrents() = %v, want empty", all)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	path := writeTorrentFile(t, "book", testPieceLength)

	// The three outcomes of model.add share one session and input field.
	ses := newTestSession(t)
	m := newModel(ses, nil)

	m.input.SetValue("  " + path + "  ")
	if got := m.add(); got != (statusMsg{status: "Added: book", resetInput: true}) {
		t.Errorf("add() = %v, want %v", got, statusMsg{status: "Added: book", resetInput: true})
	}

	m.input.SetValue(path)
	if got := m.add(); got != (statusMsg{status: "Already added: book", resetInput: true}) {
		t.Errorf("add() = %v, want %v", got, statusMsg{status: "Already added: book", resetInput: true})
	}

	m.input.SetValue(filepath.Join(t.TempDir(), "nope.torrent"))
	got := m.add()
	if _, ok := got.(errMsg); !ok {
		t.Errorf("add() = (%T) %v, want errMsg", got, got)
	}
}

func TestStop(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ses := newTestSession(t)
		tor := addTestTorrent(t, ses, "book", testPieceLength)
		if err := tor.Start(); err != nil {
			t.Fatal(err)
		}

		if got := stop(tor)(); got != (statusMsg{status: "Stopped: book"}) {
			t.Errorf("stop()() = %v, want %v", got, statusMsg{status: "Stopped: book"})
		}
	})

	t.Run("error", func(t *testing.T) {
		ses, err := torrent.NewSession(testSessionConfig(t))
		if err != nil {
			t.Fatal(err)
		}
		tor := addStoppedTorrentFile(t, ses, writeTorrentFile(t, "book", testPieceLength))
		if err := ses.Close(); err != nil {
			t.Fatal(err)
		}

		got := stop(tor)()
		if e, ok := got.(errMsg); !ok || e.err == nil {
			t.Errorf("stop()() = (%T) %v, want errMsg", got, got)
		}
	})
}

func TestStart(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ses := newTestSession(t)
		tor := addTestTorrent(t, ses, "book", testPieceLength)

		if got := start(tor)(); got != (statusMsg{status: "Started: book"}) {
			t.Errorf("start()() = %v, want %v", got, statusMsg{status: "Started: book"})
		}
	})

	t.Run("error", func(t *testing.T) {
		ses, err := torrent.NewSession(testSessionConfig(t))
		if err != nil {
			t.Fatal(err)
		}
		tor := addStoppedTorrentFile(t, ses, writeTorrentFile(t, "book", testPieceLength))
		if err := ses.Close(); err != nil {
			t.Fatal(err)
		}

		got := start(tor)()
		if e, ok := got.(errMsg); !ok || e.err == nil {
			t.Errorf("start()() = (%T) %v, want errMsg", got, got)
		}
	})
}

type failingStorageProvider struct{ err error }

func (p failingStorageProvider) GetStorage(string) (storage.Storage, error) {
	return failingStorage(p), nil
}

type failingStorage struct{ err error }

func (s failingStorage) Open(string, int64) (storage.File, bool, error) {
	return nil, false, s.err
}
func (s failingStorage) RootDir() string                      { return "" }
func (s failingStorage) Remove(*storage.Manifest, bool) error { return s.err }

func TestRemove(t *testing.T) {
	t.Run("keeps data", func(t *testing.T) {
		ses := newTestSession(t)
		tor := addTestTorrent(t, ses, "book", testPieceLength)
		dataFile := filepath.Join(tor.Dir(), "book")
		if err := os.MkdirAll(tor.Dir(), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dataFile, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		m := newModel(ses, nil)
		if got := m.remove(tor)(); got != (statusMsg{status: "Removed: book"}) {
			t.Errorf("remove()() = %v, want %v", got, statusMsg{status: "Removed: book"})
		}
		if ses.GetTorrent(tor.ID()) != nil {
			t.Error("torrent still in session")
		}
		if _, err := os.Stat(dataFile); err != nil {
			t.Errorf("data file removed: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		wantErr := errors.New("cannot delete")
		cfg := testSessionConfig(t)
		cfg.CustomStorage = failingStorageProvider{wantErr}
		ses := startTestSession(t, cfg)
		tor := addTestTorrent(t, ses, "book", testPieceLength)

		m := newModel(ses, nil)
		got := m.remove(tor)()
		if e, ok := got.(errMsg); !ok || !errors.Is(e.err, wantErr) {
			t.Errorf("remove()() = (%T) %v, want errMsg wrapping %v", got, got, wantErr)
		}
	})
}

func TestRemoveData(t *testing.T) {
	t.Run("deletes data", func(t *testing.T) {
		ses := newTestSession(t)
		tor := addTestTorrent(t, ses, "book", testPieceLength)
		if err := os.MkdirAll(tor.Dir(), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tor.Dir(), "book"), nil, 0o600); err != nil {
			t.Fatal(err)
		}

		m := newModel(ses, nil)
		m.pending = tor
		if got := m.removeData()(); got != (statusMsg{status: "Removed data: book"}) {
			t.Errorf("removeData()() = %v, want %v", got, statusMsg{status: "Removed data: book"})
		}
		if ses.GetTorrent(tor.ID()) != nil {
			t.Error("torrent still in session")
		}
		if _, err := os.Stat(tor.Dir()); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("data dir stat = %v, want os.ErrNotExist", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		wantErr := errors.New("cannot delete")
		cfg := testSessionConfig(t)
		cfg.CustomStorage = failingStorageProvider{wantErr}
		ses := startTestSession(t, cfg)
		tor := addTestTorrent(t, ses, "book", testPieceLength)

		m := newModel(ses, nil)
		m.pending = tor
		got := m.removeData()()
		if e, ok := got.(errMsg); !ok || !errors.Is(e.err, wantErr) {
			t.Errorf("removeData()() = (%T) %v, want errMsg wrapping %v", got, got, wantErr)
		}
	})
}

func TestUpdateStats(t *testing.T) {
	t.Run("empty session", func(t *testing.T) {
		ses := newTestSession(t)
		m := newModel(ses, nil)
		got := m.updateStats()()
		msg, ok := got.(updateTorrentsMsg)
		if !ok {
			t.Fatalf("updateStats()() = %T, want updateTorrentsMsg", got)
		}
		if len(msg.torrents) != 0 || len(msg.rows) != 0 {
			t.Errorf("got %d torrents and %d rows, want 0", len(msg.torrents), len(msg.rows))
		}
	})

	t.Run("sorted torrents with aligned rows", func(t *testing.T) {
		ses := newTestSession(t)
		t1 := addTestTorrent(t, ses, "first", testPieceLength)
		t2 := addTestTorrent(t, ses, "second", 2*testPieceLength)
		t3 := addTestTorrent(t, ses, "third", 3*testPieceLength)
		want := []*torrent.Torrent{t1, t2, t3}

		m := newModel(ses, nil)
		got := m.updateStats()()
		msg, ok := got.(updateTorrentsMsg)
		if !ok {
			t.Fatalf("updateStats()() = %T, want updateTorrentsMsg", got)
		}
		if len(msg.torrents) != len(want) {
			t.Fatalf("torrents = %d, want %d", len(msg.torrents), len(want))
		}
		for i, tor := range want {
			if msg.torrents[i] != tor {
				t.Errorf("torrents[%d] = %q, want %q", i, msg.torrents[i].Name(), tor.Name())
			}
			if i < len(want)-1 && msg.torrents[i].AddedAt().After(msg.torrents[i+1].AddedAt()) {
				t.Errorf("torrents[%d].AddedAt() > torrents[%d].AddedAt()", i, i+1)
			}
		}

		wantRows := make([]table.Row, len(want))
		for i, tor := range want {
			wantRows[i] = makeRow(tor)
		}
		if diff := cmp.Diff(wantRows, msg.rows); diff != "" {
			t.Errorf("rows mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestMakeRow(t *testing.T) {
	t.Run("stopped file torrent", func(t *testing.T) {
		ses := newTestSession(t)
		tor := addTestTorrent(t, ses, "book", testPieceLength)
		want := []string{"book", "Stopped", "16 kB", "0.00%", "0", "0 B/s", "0 B/s", ""}
		if got := makeRow(tor); !cmp.Equal(got, want) {
			t.Errorf("makeRow() = %v, want %v", got, want)
		}
	})

	t.Run("magnet without metadata", func(t *testing.T) {
		ses := newTestSession(t)
		uri := "magnet:?xt=urn:btih:4242e334070406956b87c25f7c36251d32743461&dn=FromMagnet"
		tor, _, err := addURI(ses, uri)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"FromMagnet", "Downloading Metadata", "0 B", "0.00%", "0", "0 B/s", "0 B/s", ""}
		if got := makeRow(tor); !cmp.Equal(got, want) {
			t.Errorf("makeRow() = %v, want %v", got, want)
		}
	})

	t.Run("complete torrent", func(t *testing.T) {
		ses := newTestSession(t)
		path := writeTorrentFile(t, "book", testPieceLength)
		tor := addStoppedTorrentFile(t, ses, path)
		if err := os.MkdirAll(tor.Dir(), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tor.Dir(), "book"), make([]byte, testPieceLength), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := tor.Start(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-tor.NotifyComplete():
		case err := <-tor.NotifyStop():
			t.Fatalf("torrent stopped: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("torrent did not complete verification")
		}

		want := []string{"book", "Seeding", "16 kB", "100.00%", "0", "0 B/s", "0 B/s", ""}
		if got := makeRow(tor); !cmp.Equal(got, want) {
			t.Errorf("makeRow() = %v, want %v", got, want)
		}
	})
}

func TestToggleFocus(t *testing.T) {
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
			if tt.fromTable {
				m.toggleFocus()
			}

			cmd := m.toggleFocus()
			if got := m.table.Focused(); got != tt.wantTable {
				t.Errorf("table.Focused() = %v, want %v", got, tt.wantTable)
			}
			if got := m.input.Focused(); got != tt.wantInput {
				t.Errorf("input.Focused() = %v, want %v", got, tt.wantInput)
			}
			if got := m.keys.inputFocused; got != tt.wantKeyFlag {
				t.Errorf("keys.inputFocused = %v, want %v", got, tt.wantKeyFlag)
			}
			if (cmd != nil) != tt.wantCmd {
				t.Errorf("cmd = %v, want non-nil = %v", cmd, tt.wantCmd)
			}
		})
	}
}

func TestFlashStatus(t *testing.T) {
	m := newModel(nil, nil)
	cmd := m.flashStatus("hello", 10*time.Millisecond)
	if m.status != "hello" || m.statusID != 1 {
		t.Errorf("status = %q, statusID = %d; want %q, 1", m.status, m.statusID, "hello")
	}
	if got := cmd(); got != (clearStatusMsg{id: 1}) {
		t.Errorf("cmd() = %v, want %v", got, clearStatusMsg{id: 1})
	}
}
