package main

import (
	"fmt"
	"os"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/log"
	clog "github.com/cenkalti/log"
	"github.com/cenkalti/rain/v2/torrent"
)

var once sync.Once

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {

	f, err := tea.LogToFile("seedlo.log", "debug")
	if err != nil {
		return err
	}
	defer f.Close()

	torCfg := torrent.DefaultConfig // don't pass a zero-value Config
	torCfg.CustomLogHandler = clog.NewFileHandler(f)
	torCfg.DataDirIncludesTorrentID = false

	ses, err := torrent.NewSession(torCfg)
	if err != nil {
		return err
	}

	cleanup := func() {
		once.Do(func() {
			if err := ses.Close(); err != nil {
				log.Error("cleanup error:", err)
			}
		})
	}
	defer cleanup()

	m := newModel(ses, cleanup)
	_, err = tea.NewProgram(m).Run()

	return err
}
