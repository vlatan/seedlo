package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	clog "github.com/cenkalti/log"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestDefaultCfg(t *testing.T) {

	homeDir := "/home/user/"
	p := filepath.FromSlash

	want := Config{
		DownloadDir:     p(homeDir + "Downloads"),
		DBFile:          p(homeDir + ".local/share/seedlo/session.db"),
		LogFile:         p(homeDir + ".local/state/seedlo/seedlo.log"),
		FilePermissions: "750",
		Debug:           false,
	}

	if got := defaultCfg(p(homeDir)); got != want {
		t.Errorf("Default() = %+v, want = %+v", got, want)
	}
}
func TestExpandHome(t *testing.T) {

	tests := []struct {
		name string
		path string
		home string
		want string
	}{
		{"empty path", "", "/home/user/", ""},
		{"no tilde", "/foo/bar", "/home/user/", "/foo/bar"},
		{"just tilde", "~", "/home/user/", "/home/user"},
		{"just tilde, empty home", "~", "", "~"},
		{"just tilde with slash", "~/", "/home/user/", "/home/user"},
		{"starts with tilde without slash", "~bob/foo", "/home/user/", "~bob/foo"},
		{"has tilde mid-path", "/foo/~/bar", "/home/user/", "/foo/~/bar"},
		{"starts with tilde with slash", "~/foo/bar", "/home/user/", "/home/user/foo/bar"},
		{"starts with tilde with slash, empty home", "~/foo", "", "~/foo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := expandHome(tt.path, tt.home); got != tt.want {
				t.Errorf(
					"expandHome(%q, %q) = %q, want = %q",
					tt.path, tt.home, got, tt.want,
				)
			}
		})
	}
}

// isolate points HOME at a temp dir and blanks every variable Load reads.
// Can't run this func in parallel tests - t.Parallel.
func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows home
	for _, k := range []string{
		"DOWNLOAD_DIR",
		"DB_FILE",
		"LOG_FILE",
		"FILE_PERMISSIONS",
		"DEBUG",
	} {
		t.Setenv("SEEDLO_"+k, "")
	}
	return home
}

// writeFile encodes v as TOML into a temp file
func writeFile(t *testing.T, v any) string {

	t.Helper()
	if v == nil {
		v = make(map[string]any)
	}

	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(v); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestLoad(t *testing.T) {

	home := isolate(t)
	defaultCfg := defaultCfg(home)
	defaultCfg.loaded = true

	fileCfg := Config{
		DownloadDir:     "/f/dl",
		DBFile:          "/f/db",
		LogFile:         "/f/log",
		FilePermissions: "0600",
		Debug:           true,
		loaded:          true,
	}

	tildeCfg := Config{
		DownloadDir: "~/dl",
		DBFile:      "~/db",
		loaded:      true,
	}

	env := map[string]string{
		"SEEDLO_DOWNLOAD_DIR":     "/e/dl",
		"SEEDLO_DB_FILE":          "/e/db",
		"SEEDLO_LOG_FILE":         "/e/log",
		"SEEDLO_FILE_PERMISSIONS": "0700",
		"SEEDLO_DEBUG":            "false",
	}

	envCfg := Config{
		DownloadDir:     env["SEEDLO_DOWNLOAD_DIR"],
		DBFile:          env["SEEDLO_DB_FILE"],
		LogFile:         env["SEEDLO_LOG_FILE"],
		FilePermissions: env["SEEDLO_FILE_PERMISSIONS"],
		Debug:           false,
		loaded:          true,
	}

	expandedCfg := defaultCfg
	expandedCfg.DownloadDir = filepath.Join(home, "dl")
	expandedCfg.DBFile = filepath.Join(home, "db")
	expandedCfg.LogFile = filepath.Join(home, "log")

	tests := []struct {
		name        string
		fileContent Config // written to a temp TOML file
		env         map[string]string
		want        Config
	}{
		{
			name:        "empty values fall back",
			fileContent: Config{},
			want:        defaultCfg,
		},
		{
			name:        "file overrides defaults",
			fileContent: fileCfg,
			want:        fileCfg,
		},
		{
			name:        "empty env var is ignored",
			fileContent: fileCfg,
			env:         map[string]string{"SEEDLO_DB_FILE": ""},
			want:        fileCfg,
		},
		{
			name:        "env overrides file",
			fileContent: fileCfg,
			env:         env,
			want:        envCfg,
		},
		{
			name:        "tilde expanded",
			fileContent: tildeCfg,
			env:         map[string]string{"SEEDLO_LOG_FILE": "~/log"},
			want:        expandedCfg,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfgFile := writeFile(t, tt.fileContent)
			got, err := Load(cfgFile)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}

			if got != tt.want {
				t.Errorf("got = %+v, want = %+v", got, tt.want)
			}
		})
	}
}

func TestLoad_MissingFile(t *testing.T) {

	home := isolate(t)
	defaultCfg := defaultCfg(home)
	defaultCfg.loaded = true

	got, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if want := defaultCfg; got != want {
		t.Errorf("got = %+v, want = %+v", got, want)
	}
}

func TestLoad_Errors(t *testing.T) {

	t.Run("no home dir", func(t *testing.T) {
		isolate(t)
		t.Setenv("HOME", "")
		t.Setenv("USERPROFILE", "")
		if _, err := Load("unused"); err == nil {
			t.Fatal("want error")
		}
	})

	t.Run("malformed toml", func(t *testing.T) {
		isolate(t)
		_, err := Load(writeFile(t, []byte("download_dir =")))
		if _, ok := errors.AsType[toml.ParseError](err); !ok {
			t.Fatalf("got = %v, want = toml.ParseError", err)
		}
	})

	t.Run("wrong type", func(t *testing.T) {
		isolate(t)
		cfgFile := writeFile(t, map[string]any{"debug": "yes"})
		if _, err := Load(cfgFile); err == nil {
			t.Fatal("want error")
		}
	})

	t.Run("unreadable path", func(t *testing.T) {
		isolate(t)
		if _, err := Load(t.TempDir()); err == nil { // a directory
			t.Fatal("want error")
		}
	})

	t.Run("bad SEEDLO_DEBUG", func(t *testing.T) {
		isolate(t)
		t.Setenv("SEEDLO_DEBUG", "maybe")
		_, err := Load(writeFile(t, nil))
		if !errors.Is(err, strconv.ErrSyntax) {
			t.Fatalf("got %v, want strconv.ErrSyntax", err)
		}
	})
}

// The key names are typed out on purpose: renaming a TOML tag must fail this test.
func TestLoad_KeyNames(t *testing.T) {

	isolate(t)

	cfgFile := writeFile(t, map[string]any{
		"download_dir":     "/k/dl",
		"db_file":          "/k/db",
		"log_file":         "/k/log",
		"file_permissions": "0600",
		"debug":            true,
	})

	got, err := Load(cfgFile)
	if err != nil {
		t.Fatal(err)
	}

	want := Config{
		DownloadDir:     "/k/dl",
		DBFile:          "/k/db",
		LogFile:         "/k/log",
		FilePermissions: "0600",
		Debug:           true,
		loaded:          true,
	}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestRain(t *testing.T) {

	home := isolate(t)
	cfg := defaultCfg(home)
	cfg.Debug = true // to notice if the method missed to apply this
	cfg.loaded = true

	logFile, err := os.CreateTemp(t.TempDir(), "rain-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()

	// Ommiting the handler, testing it separately below
	want := torrent.DefaultConfig
	want.DataDirIncludesTorrentID = false
	want.RPCEnabled = false
	want.DataDir = cfg.DownloadDir
	want.Database = cfg.DBFile
	want.FilePermissions = 0o750
	want.Debug = cfg.Debug

	got, err := cfg.Rain(logFile)
	if err != nil {
		t.Fatal(err)
	}

	ignore := cmpopts.IgnoreFields(torrent.Config{}, "CustomLogHandler")
	if diff := cmp.Diff(want, got, ignore); diff != "" {
		t.Errorf("Rain() mismatch (-want +got):\n%s", diff)
	}

	if got.CustomLogHandler == nil {
		t.Error("CustomLogHandler is nil")
	}

	// Check if the handler uses the provided log file
	const msg = "probe"
	got.CustomLogHandler.Handle(&clog.Record{Message: msg})

	data, err := os.ReadFile(logFile.Name())
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), msg) {
		t.Errorf("log file = %q, want it to contain %q", data, msg)
	}
}

func TestRain_Errors(t *testing.T) {

	home := isolate(t)
	cfg := defaultCfg(home)
	badFilePermsCfg := cfg
	badFilePermsCfg.loaded = true
	badFilePermsCfg.FilePermissions = "yes"

	logFile, err := os.CreateTemp(t.TempDir(), "rain-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()

	t.Run("config not loaded", func(t *testing.T) {
		if _, err := cfg.Rain(logFile); err == nil {
			t.Fatal("want error")
		}
	})

	t.Run("malformed file permissions", func(t *testing.T) {
		if _, err := badFilePermsCfg.Rain(logFile); err == nil {
			t.Fatal("want error")
		}
	})
}
