package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/BurntSushi/toml"
)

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
	for _, k := range []string{"DOWNLOAD_DIR", "DB_FILE", "LOG_FILE", "FILE_PERMISSIONS", "DEBUG"} {
		t.Setenv("SEEDLO_"+k, "")
	}
	return home
}

// writeFile writes new temp file with provided content
func writeFile(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// writeConfig encodes v as TOML into a temp file.
func writeConfig(t *testing.T, v any) string {
	t.Helper()
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(v); err != nil {
		t.Fatal(err)
	}
	return writeFile(t, buf.Bytes())
}

func TestLoad(t *testing.T) {

	home := isolate(t)

	defaultCfg := Config{
		DownloadDir:     filepath.Join(home, "Downloads"),
		DBFile:          filepath.Join(home, ".local/share/seedlo/session.db"),
		LogFile:         filepath.Join(home, ".local/state/seedlo/seedlo.log"),
		FilePermissions: "750",
		Debug:           false,
		loaded:          true, // need to set true for the want comparison
	}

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
		name string
		file Config // written to a temp TOML file
		env  map[string]string
		want Config
	}{
		{
			name: "empty values fall back",
			file: Config{},
			want: defaultCfg,
		},
		{
			name: "file overrides defaults",
			file: fileCfg,
			want: fileCfg,
		},
		{
			name: "empty env var is ignored",
			file: fileCfg,
			env:  map[string]string{"SEEDLO_DB_FILE": ""},
			want: fileCfg,
		},
		{
			name: "env overrides file",
			file: fileCfg,
			env:  env,
			want: envCfg,
		},
		{
			name: "tilde expanded",
			file: tildeCfg,
			env:  map[string]string{"SEEDLO_LOG_FILE": "~/log"},
			want: expandedCfg,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			configFile := writeConfig(t, tt.file)
			got, err := Load(configFile)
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
	defaultCfg := Config{
		DownloadDir:     filepath.Join(home, "Downloads"),
		DBFile:          filepath.Join(home, ".local/share/seedlo/session.db"),
		LogFile:         filepath.Join(home, ".local/state/seedlo/seedlo.log"),
		FilePermissions: "750",
		Debug:           false,
		loaded:          true, // need to set true for the want comparison
	}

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
		if _, err := Load(writeConfig(t, map[string]any{"debug": "yes"})); err == nil {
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
	got, err := Load(writeConfig(t, map[string]any{
		"download_dir":     "/k/dl",
		"db_file":          "/k/db",
		"log_file":         "/k/log",
		"file_permissions": "0600",
		"debug":            true,
	}))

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
