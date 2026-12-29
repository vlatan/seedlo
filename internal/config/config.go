package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	clog "github.com/cenkalti/log"
	"github.com/cenkalti/rain/v2/torrent"
)

type Config struct {
	DownloadDir     string `toml:"download_dir"`
	DBFile          string `toml:"db_file"`
	LogFile         string `toml:"log_file"`
	FilePermissions string `toml:"file_permissions"`
	Debug           bool   `toml:"debug"`
	loaded          bool
}

func defaultCfg(home string) Config {
	return Config{
		DownloadDir:     filepath.Join(home, "Downloads"),
		DBFile:          filepath.Join(home, ".local/share/seedlo/session.db"),
		LogFile:         filepath.Join(home, ".local/state/seedlo/seedlo.log"),
		FilePermissions: "750",
		Debug:           false,
	}
}

func Load(path string) (Config, error) {

	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("cannot determine home dir: %w", err)
	}

	def := defaultCfg(home)
	cfg := def

	// Decode a toml config file
	if _, err := toml.DecodeFile(path, &cfg); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, err
	}

	// In case the toml config file contains empty strings as values
	if cfg.DownloadDir == "" {
		cfg.DownloadDir = def.DownloadDir
	}

	if cfg.DBFile == "" {
		cfg.DBFile = def.DBFile
	}

	if cfg.LogFile == "" {
		cfg.LogFile = def.LogFile
	}

	if cfg.FilePermissions == "" {
		cfg.FilePermissions = def.FilePermissions
	}

	// env vars take precedence
	if v := os.Getenv("SEEDLO_DOWNLOAD_DIR"); v != "" {
		cfg.DownloadDir = v
	}

	if v := os.Getenv("SEEDLO_DB_FILE"); v != "" {
		cfg.DBFile = v
	}

	if v := os.Getenv("SEEDLO_LOG_FILE"); v != "" {
		cfg.LogFile = v
	}

	if v := os.Getenv("SEEDLO_FILE_PERMISSIONS"); v != "" {
		cfg.FilePermissions = v
	}

	if v := os.Getenv("SEEDLO_DEBUG"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("SEEDLO_DEBUG: %w", err)
		}
		cfg.Debug = b
	}

	cfg.DownloadDir = expandHome(cfg.DownloadDir, home)
	cfg.DBFile = expandHome(cfg.DBFile, home)
	cfg.LogFile = expandHome(cfg.LogFile, home)
	cfg.loaded = true

	return cfg, nil
}

func (c Config) Rain(logFile *os.File) (torrent.Config, error) {

	if !c.loaded {
		return torrent.Config{}, errors.New(
			"config must be loaded first with Load()",
		)
	}

	perm, err := strconv.ParseUint(
		strings.TrimPrefix(c.FilePermissions, "0o"), 8, 32,
	)

	if err != nil || perm == 0 || perm > 0o777 {
		return torrent.Config{}, fmt.Errorf(
			"file_permissions %q: must be octal from 1 to 777",
			c.FilePermissions,
		)
	}

	rc := torrent.DefaultConfig // copy, never a zero Config
	rc.DataDirIncludesTorrentID = false
	rc.RPCEnabled = false
	rc.CustomLogHandler = clog.NewFileHandler(logFile)
	rc.DataDir = c.DownloadDir
	rc.Database = c.DBFile
	rc.FilePermissions = fs.FileMode(perm)
	rc.Debug = c.Debug
	return rc, nil
}

// expandHome replaces the "~" symbol with full home path
func expandHome(p, home string) string {
	if home != "" && (p == "~" || strings.HasPrefix(p, "~/")) {
		return filepath.Join(home, p[1:])
	}
	return p
}
