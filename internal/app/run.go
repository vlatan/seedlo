package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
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

// Run executes the application with the given command-line arguments.
func Run(args []string) error {
	return run(args, torrent.NewSession, func(m tea.Model) error {
		_, err := tea.NewProgram(m).Run()
		return err
	})
}

func run(
	args []string,
	newSession func(torrent.Config) (*torrent.Session, error),
	runProgram func(tea.Model) error,
) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	fs := flag.NewFlagSet("seedlo", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfgDefPath := filepath.Join(dir, "seedlo", "config.toml")
	cfgPath := fs.String("config", cfgDefPath, "path to config file")
	showVersion := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(os.Stderr)
			fs.Usage()
			return nil
		}
		return err
	}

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

	ses, err := newSession(rc)
	if err != nil {
		return err
	}

	var once sync.Once
	cleanup := func() {
		once.Do(func() {
			if err := ses.Close(); err != nil {
				slog.Error("failed to perform terdown", "error", err)
			}
		})
	}
	defer cleanup()

	m := newModel(ses, cleanup)
	return runProgram(m)
}

func rotateLog(path string) {
	if fi, err := os.Stat(path); err == nil && fi.Size() > maxLogSize {
		_ = os.Rename(path, path+".old") // replaces any previous .old
	}
}
