https://github.com/charmbracelet/lipgloss
https://github.com/charmbracelet/bubbletea/tree/main/examples
https://github.com/cenkalti/rain
https://github.com/anacrolix/torrent
https://github.com/charmbracelet/bubbletea/blob/main/examples/help/main.go
https://github.com/charmbracelet/bubbletea/blob/main/examples/progress-static/main.go
https://github.com/charmbracelet/bubbletea/blob/main/examples/table/main.go

- Maybe use bubbletea table instead of the lipgloss one.
  Implement torrent selecting and actions on them, like delete, stop, see details, etc.
  Manage long list of torrents (the list should be scrollable if too long)
  Use list of torrents instead of map if the bubbles table is scrollable out of the box
- Do not send the rows in a message, make the cmd method and modify on the model
- Blink the input after focused coming from table
- Set auto way to calculate the name column width
- Provide config for enabling debug, custom dirs and other flags
- Provide help legend.
