Seedlo
======

Minimalist, high-performance torrent client for the terminal in Go.

Features
--------

- Submit magnet link or a local `.torrent` file.
- Add, stop, resume, remove, and remove+data torrent.
- Most common stats such as: name, status, size, progress, peers, download/upload speed, and ETA.
- Default config and the ability to provide your own config.

Screenshot
----------

![Seedlo Screenshot](screenshot.png)

Installation
------------

### Binaries

Download the latest binary from the [releases page](https://github.com/vlatan/seedlo/releases).

### From Source

```sh
go install github.com/vlatan/seedlo/cmd/seedlo@latest
```

Quick Start
-----------

Start the TUI.

```sh
seedlo
```

- Move the focus with `tab` between the input and the table.
- Read the help menus on the input and the table and use the key bindings provided.
- You can expand the help menus to see all available options.

Configuration
-------------

**Seedlo** works with a default config out of the box, but you can alter this with a config file placed in your config directory. For example, on Linux: `$HOME/.config/seedlo/config.toml`.

```toml
download_dir = "~/Downloads"
db_file = "~/.local/share/seedlo/session.db"
log_file = "~/.local/state/seedlo/seedlo.log"
file_permissions = "750"
debug = false
```

Alternatively you can provide your own config filepath as an argument:

```sh
seedlo --config /path/to/config.toml
```

Or you can provide environment variables prefixed with `SEEDLO_` which take precedence.

License
-------

[![License: MIT](https://img.shields.io/github/license/vlatan/seedlo?label=License)](/LICENSE "License: MIT")
