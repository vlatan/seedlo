https://github.com/charmbracelet/lipgloss
https://github.com/charmbracelet/bubbletea/tree/main/examples
https://github.com/cenkalti/rain
https://github.com/anacrolix/torrent
https://github.com/charmbracelet/bubbletea/blob/main/examples/help/main.go
https://github.com/charmbracelet/bubbletea/blob/main/examples/progress-static/main.go
https://github.com/charmbracelet/bubbletea/blob/main/examples/table/main.go

- Implement torrent selecting and actions on them, like delete, stop, see details, etc.
- Use list of torrents instead of map if the bubbles table is scrollable out of the box
- Use different border collor on focus
- Provide config for enabling debug, custom dirs and other flags
- Provide help legend.

Note:

- Do not mutate the *model in a goroutine (cmd), you risk data race.
- Do not mutate the model in the View() method, it's a value-reciever method.
