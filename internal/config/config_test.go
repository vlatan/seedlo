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
