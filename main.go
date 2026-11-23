package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	clog "github.com/cenkalti/log"
	"github.com/cenkalti/rain/v2/torrent"
)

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
	defer ses.Close()

	m := initialModel(ses)
	_, err = tea.NewProgram(m).Run()

	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
