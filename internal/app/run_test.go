package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/vlatan/seedlo/internal/build"
)

var errRunSentinel = errors.New("sentinel")

type runSpy struct {
	newSessionCalls int
	rainConfig      torrent.Config
	newSessionErr   error
	programCalls    int
	model           tea.Model
	programErr      error
	onProgram       func(tea.Model) error
	session         *torrent.Session
}

// isolateRunEnv points HOME at a temp dir and blanks every variable config.Load reads.
// Can't be used in parallel tests.
func isolateRunEnv(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, k := range []string{
		"DOWNLOAD_DIR", "DB_FILE", "LOG_FILE", "FILE_PERMISSIONS", "DEBUG",
	} {
		t.Setenv("SEEDLO_"+k, "")
	}
	return home
}

func captureFile(t *testing.T, target **os.File, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	prev := *target
	*target = w
	t.Cleanup(func() {
		*target = prev
		_ = r.Close()
		_ = w.Close()
	})

	fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// testRun injects only the two seams the test environment can't provide:
// a session without network/DHT listeners, and the TUI program.
func testRun(t *testing.T) (func([]string) error, *runSpy) {
	t.Helper()
	isolateRunEnv(t)
	spy := &runSpy{}
	newSession := func(rc torrent.Config) (*torrent.Session, error) {
		spy.newSessionCalls++
		spy.rainConfig = rc
		if spy.newSessionErr != nil {
			return nil, spy.newSessionErr
		}
		// run's deferred cleanup closes this session; do not register t.Cleanup.
		cfg := testSessionConfig(t)
		cfg.CustomLogHandler = rc.CustomLogHandler
		ses, err := torrent.NewSession(cfg)
		if err != nil {
			return nil, err
		}
		spy.session = ses
		return ses, nil
	}
	runProgram := func(m tea.Model) error {
		spy.programCalls++
		spy.model = m
		if spy.onProgram != nil {
			return spy.onProgram(m)
		}
		return spy.programErr
	}
	return func(args []string) error { return run(args, newSession, runProgram) }, spy
}

func writeRunConfigTo(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Clean(path), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeRunConfig(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.toml")
	writeRunConfigTo(t, p, content)
	return p
}

func runConfigTOML(dir string) string {
	return fmt.Sprintf(
		"download_dir = %q\ndb_file = %q\nlog_file = %q\n",
		filepath.Join(dir, "downloads"),
		filepath.Join(dir, "state", "session.db"),
		filepath.Join(dir, "state", "seedlo.log"),
	)
}

// validRunConfig writes a TOML config whose paths all live in a temp dir.
func validRunConfig(t *testing.T) (path, dir, logFile, dbFile string) {
	t.Helper()
	dir = t.TempDir()
	logFile = filepath.Join(dir, "state", "seedlo.log")
	dbFile = filepath.Join(dir, "state", "session.db")
	return writeRunConfig(t, runConfigTOML(dir)), dir, logFile, dbFile
}

func writeSparseFile(t *testing.T, path string, size int64) {
	t.Helper()
	f, err := os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRotateLog(t *testing.T) {
	tests := []struct {
		name       string
		size       int64 // -1 means no file
		oldContent string
		wantOld    bool
	}{
		{"missing file", -1, "", false},
		{"small file", 8, "", false},
		{"at threshold", maxLogSize, "", false},
		{"over threshold", maxLogSize + 1, "", true},
		{"replaces previous .old", maxLogSize + 1, "old", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "seedlo.log")
			oldPath := path + ".old"
			if tt.size >= 0 {
				writeSparseFile(t, path, tt.size)
			}
			if tt.oldContent != "" {
				if err := os.WriteFile(oldPath, []byte(tt.oldContent), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			rotateLog(path)

			fi, err := os.Stat(oldPath)
			if got := err == nil; got != tt.wantOld {
				t.Errorf(".old exists = %v, want %v", got, tt.wantOld)
			}
			if tt.wantOld {
				if got := fi.Size(); got != tt.size {
					t.Errorf(".old size = %v, want %v", got, tt.size)
				}
				if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
					t.Error("original file still exists after rotation")
				}
			} else if tt.size >= 0 {
				fi, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if got := fi.Size(); got != tt.size {
					t.Errorf("original size = %v, want %v", got, tt.size)
				}
			}
		})
	}
}

func TestRotateLog_RenameError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seedlo.log")
	if err := os.MkdirAll(path+".old", 0o750); err != nil {
		t.Fatal(err)
	}
	writeSparseFile(t, path, maxLogSize+1)

	rotateLog(path)

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fi.Size(), int64(maxLogSize+1); got != want {
		t.Errorf("original size = %v, want %v", got, want)
	}
}

func TestRun_VersionEntryPoint(t *testing.T) {
	isolateRunEnv(t)
	got := captureFile(t, &os.Stdout, func() {
		if err := Run([]string{"-version"}); err != nil {
			t.Fatal(err)
		}
	})
	if want := build.Version() + "\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestRun_Version(t *testing.T) {
	callRun, spy := testRun(t)
	badCfg := writeRunConfig(t, "download_dir =")
	got := captureFile(t, &os.Stdout, func() {
		if err := callRun([]string{"-version", "-config", badCfg}); err != nil {
			t.Fatal(err)
		}
	})
	if want := build.Version() + "\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if spy.newSessionCalls != 0 || spy.programCalls != 0 {
		t.Errorf("unexpected calls: session=%d program=%d", spy.newSessionCalls, spy.programCalls)
	}
}

func TestRun_Help(t *testing.T) {
	callRun, spy := testRun(t)
	got := captureFile(t, &os.Stderr, func() {
		if err := callRun([]string{"-h"}); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(got, "Usage of seedlo:") {
		t.Errorf("stderr = %q, want usage output", got)
	}
	if spy.newSessionCalls != 0 || spy.programCalls != 0 {
		t.Errorf("unexpected calls: session=%d program=%d", spy.newSessionCalls, spy.programCalls)
	}
}

func TestRun_FlagError(t *testing.T) {
	callRun, spy := testRun(t)
	err := callRun([]string{"-unknown"})
	if err == nil || !strings.Contains(err.Error(), "flag provided but not defined: -unknown") {
		t.Errorf("run() = %v, want undefined flag error", err)
	}
	if spy.newSessionCalls != 0 || spy.programCalls != 0 {
		t.Errorf("unexpected calls: session=%d program=%d", spy.newSessionCalls, spy.programCalls)
	}
}

func TestRun_UserConfigDirError(t *testing.T) {
	callRun, spy := testRun(t)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	err := callRun(nil)
	if err == nil || strings.HasPrefix(err.Error(), "config error:") {
		t.Errorf("run() = %v, want os.UserConfigDir error", err)
	}
	if spy.newSessionCalls != 0 || spy.programCalls != 0 {
		t.Errorf("unexpected calls: session=%d program=%d", spy.newSessionCalls, spy.programCalls)
	}
}

func TestRun_ConfigPath(t *testing.T) {
	tests := []struct {
		name           string
		defaultContent string
		useDefault     bool
	}{
		{"default path", "", true},
		{"-config overrides default", "download_dir =", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			callRun, spy := testRun(t)
			cfgFile, dir, _, _ := validRunConfig(t)
			content := runConfigTOML(dir)
			if tt.defaultContent != "" {
				content = tt.defaultContent
			}
			configDir, err := os.UserConfigDir()
			if err != nil {
				t.Fatal(err)
			}
			defPath := filepath.Join(configDir, "seedlo", "config.toml")
			if err := os.MkdirAll(filepath.Dir(defPath), 0o750); err != nil {
				t.Fatal(err)
			}
			writeRunConfigTo(t, defPath, content)

			args := []string{"-config", cfgFile}
			if tt.useDefault {
				args = nil
			}
			if err := callRun(args); err != nil {
				t.Fatal(err)
			}
			if spy.newSessionCalls != 1 || spy.programCalls != 1 {
				t.Errorf("calls: session=%d program=%d, want 1 each",
					spy.newSessionCalls, spy.programCalls)
			}
		})
	}
}

func TestRun_ConfigError(t *testing.T) {
	tests := []struct {
		name    string
		content string
		env     map[string]string
		wantErr string
	}{
		{"malformed toml", "download_dir =", nil, "toml"},
		{"bad file permissions", "file_permissions = \"yes\"\n", nil, "file_permissions"},
		{"bad debug env", "", map[string]string{"SEEDLO_DEBUG": "maybe"}, "SEEDLO_DEBUG"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			callRun, spy := testRun(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfgFile := writeRunConfig(t, tt.content)

			err := callRun([]string{"-config", cfgFile})
			if err == nil {
				t.Fatal("want error")
			}
			if !strings.HasPrefix(err.Error(), "config error:") {
				t.Errorf("error = %q, want prefix %q", err, "config error:")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want to contain %q", err, tt.wantErr)
			}
			if spy.newSessionCalls != 0 || spy.programCalls != 0 {
				t.Errorf("unexpected calls: session=%d program=%d",
					spy.newSessionCalls, spy.programCalls)
			}

			if tt.name == "bad file permissions" {
				home, err := os.UserHomeDir()
				if err != nil {
					t.Fatal(err)
				}
				for _, p := range []string{
					filepath.Join(home, "Downloads"),
					filepath.Join(home, ".local", "share", "seedlo"),
					filepath.Join(home, ".local", "state", "seedlo", "seedlo.log"),
				} {
					if _, err := os.Stat(p); err != nil {
						t.Errorf("expected path %q: %v", p, err)
					}
				}
			}
		})
	}
}

func TestRun_MkdirAllError(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(dir, "log", "seedlo.log")
	cfgFile := writeRunConfig(t, fmt.Sprintf(
		"download_dir = %q\ndb_file = %q\nlog_file = %q\n",
		blocker, filepath.Join(dir, "db", "session.db"), logFile,
	))
	callRun, spy := testRun(t)

	err := callRun([]string{"-config", cfgFile})
	if err == nil || !strings.HasPrefix(err.Error(), "cannot create dir:") {
		t.Errorf("run() = %v, want prefix %q", err, "cannot create dir:")
	}
	if _, err := os.Stat(logFile); !errors.Is(err, os.ErrNotExist) {
		t.Error("log file created despite MkdirAll failure")
	}
	if spy.newSessionCalls != 0 {
		t.Errorf("newSession calls = %v, want %v", spy.newSessionCalls, 0)
	}
}

func TestRun_LogFileError(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, "log")
	if err := os.MkdirAll(logDir, 0o750); err != nil {
		t.Fatal(err)
	}
	cfgFile := writeRunConfig(t, fmt.Sprintf(
		"download_dir = %q\ndb_file = %q\nlog_file = %q\n",
		filepath.Join(dir, "dl"), filepath.Join(dir, "db", "session.db"), logDir,
	))
	callRun, spy := testRun(t)

	err := callRun([]string{"-config", cfgFile})
	if err == nil || strings.HasPrefix(err.Error(), "config error:") {
		t.Errorf("run() = %v, want log file error", err)
	}
	if spy.newSessionCalls != 0 {
		t.Errorf("newSession calls = %v, want %v", spy.newSessionCalls, 0)
	}
}

func TestRun_NewSessionError(t *testing.T) {
	callRun, spy := testRun(t)
	cfgFile, dir, logFile, dbFile := validRunConfig(t)
	spy.newSessionErr = errRunSentinel

	err := callRun([]string{"-config", cfgFile})
	if !errors.Is(err, errRunSentinel) {
		t.Errorf("run() = %v, want %v", err, errRunSentinel)
	}
	if spy.programCalls != 0 {
		t.Errorf("program calls = %v, want %v", spy.programCalls, 0)
	}

	rc := spy.rainConfig
	if got, want := rc.DataDir, filepath.Join(dir, "downloads"); got != want {
		t.Errorf("rainConfig.DataDir = %q, want %q", got, want)
	}
	if got, want := rc.Database, dbFile; got != want {
		t.Errorf("rainConfig.Database = %q, want %q", got, want)
	}
	if got, want := rc.FilePermissions, os.FileMode(0o750); got != want {
		t.Errorf("rainConfig.FilePermissions = %v, want %v", got, want)
	}
	if rc.CustomLogHandler == nil {
		t.Error("rainConfig.CustomLogHandler is nil")
	}
	if rc.RPCEnabled || rc.DataDirIncludesTorrentID {
		t.Error("rainConfig has RPC or data dir ID enabled")
	}
	if _, err := os.Stat(logFile); err != nil {
		t.Errorf("log file = %v, want created", err)
	}
}

func TestRun_RotateLog(t *testing.T) {
	callRun, spy := testRun(t)
	cfgFile, _, logFile, _ := validRunConfig(t)
	if err := os.MkdirAll(filepath.Dir(logFile), 0o750); err != nil {
		t.Fatal(err)
	}
	writeSparseFile(t, logFile, maxLogSize+1)
	spy.newSessionErr = errRunSentinel

	if err := callRun([]string{"-config", cfgFile}); !errors.Is(err, errRunSentinel) {
		t.Fatalf("run() = %v, want %v", err, errRunSentinel)
	}
	fi, err := os.Stat(logFile + ".old")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fi.Size(), int64(maxLogSize+1); got != want {
		t.Errorf(".old size = %v, want %v", got, want)
	}
	fi, err = os.Stat(logFile)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fi.Size(), int64(0); got != want {
		t.Errorf("new log size = %v, want %v", got, want)
	}
}

func TestRun_ProgramLifecycle(t *testing.T) {
	callRun, spy := testRun(t)
	cfgFile, _, _, _ := validRunConfig(t)

	if err := callRun([]string{"-config", cfgFile}); err != nil {
		t.Fatal(err)
	}
	if spy.newSessionCalls != 1 || spy.programCalls != 1 {
		t.Errorf("calls: newSession=%d program=%d, want 1 each",
			spy.newSessionCalls, spy.programCalls)
	}
	m, ok := spy.model.(model)
	if !ok {
		t.Fatalf("program model = %T, want model", spy.model)
	}
	if m.ses != spy.session {
		t.Errorf("model.ses = %p, want %p", m.ses, spy.session)
	}
	if m.cleanup == nil {
		t.Error("model.cleanup is nil")
	}
	if got, want := m.version, build.Version(); got != want {
		t.Errorf("model.version = %q, want %q", got, want)
	}
}

func TestRun_ProgramErrorCleansUpOnce(t *testing.T) {
	callRun, spy := testRun(t)
	cfgFile, _, _, _ := validRunConfig(t)
	spy.onProgram = func(m tea.Model) error {
		m.(model).cleanup()
		m.(model).cleanup()
		return errRunSentinel
	}

	err := callRun([]string{"-config", cfgFile})
	if !errors.Is(err, errRunSentinel) {
		t.Errorf("run() = %v, want %v", err, errRunSentinel)
	}
	if spy.programCalls != 1 {
		t.Errorf("program calls = %v, want %v", spy.programCalls, 1)
	}
}
