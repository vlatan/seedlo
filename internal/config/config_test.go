package config

import (
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {

	homeDir := "/home/user/"
	p := filepath.FromSlash

	want := Config{
		DownloadDir:     p(homeDir + "Downloads"),
		DBFile:          p(homeDir + ".local/share/seedlo/session.db"),
		LogFile:         p(homeDir + ".local/state/seedlo/seedlo.log"),
		FilePermissions: "750",
		Debug:           false,
	}

	if got := Default(p(homeDir)); got != want {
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
				t.Errorf("expandHome(%q, %q) = %q, want = %q", tt.path, tt.home, got, tt.want)
			}
		})
	}
}
