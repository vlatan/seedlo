package app

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/vlatan/seedlo/internal/build"
	"github.com/vlatan/seedlo/internal/config"
)

const maxLogSize = 10 << 20 // 10 MB
var once sync.Once

func Run() error {

	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	cfgDefPath := filepath.Join(dir, "seedlo", "config.toml")
	cfgPath := flag.String("config", cfgDefPath, "path to config file")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(build.Version())
		return nil
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	// Make sure parent dirs exist
	for _, p := range []string{cfg.DownloadDir, filepath.Dir(cfg.DBFile), filepath.Dir(cfg.LogFile)} {
		if err := os.MkdirAll(p, 0o750); err != nil {
			return fmt.Errorf("cannot create dir: %w", err)
		}
	}

	rotateLog(cfg.LogFile)

	f, err := tea.LogToFile(cfg.LogFile, "debug")
	if err != nil {
		return err
	}
	defer f.Close()

	rc, err := cfg.Rain(f)
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	ses, err := torrent.NewSession(rc)
	if err != nil {
		return err
	}

	cleanup := func() {
		once.Do(func() {
			if err := ses.Close(); err != nil {
				slog.Error(
					"failed to perform terdown",
					"error", err,
				)
			}
		})
	}
	defer cleanup()

	m := newModel(ses, cleanup)
	_, err = tea.NewProgram(m).Run()

	return err
}

func rotateLog(path string) {
	if fi, err := os.Stat(path); err == nil && fi.Size() > maxLogSize {
		_ = os.Rename(path, path+".old") // replaces any previous .old
	}
}
