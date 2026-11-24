package main

import (
	"fmt"
	"log/slog"
	"os"
	"sync"

	tea "charm.land/bubbletea/v2"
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

	f, err := tea.LogToFile("log.out", "debug")
	if err != nil {
		return err
	}
	defer f.Close()

	cfg := torrent.DefaultConfig // don't pass a zero-value Config
	cfg.CustomLogHandler = clog.NewFileHandler(f)
	ses, err := torrent.NewSession(cfg)
	if err != nil {
		return err
	}

	cleanup := func() {
		once.Do(func() {
			if err := ses.Close(); err != nil {
				slog.Error("cleanup error", "error", err)
			}
		})
	}
	defer cleanup()

	m := initialModel(ses, cleanup)
	_, err = tea.NewProgram(m).Run()

	return err
}
