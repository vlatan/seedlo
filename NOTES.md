https://github.com/charmbracelet/lipgloss
https://github.com/charmbracelet/bubbletea/tree/main/examples
https://github.com/cenkalti/rain
https://github.com/anacrolix/torrent
https://github.com/charmbracelet/bubbletea/blob/main/examples/help/main.go
https://github.com/charmbracelet/bubbletea/blob/main/examples/progress-static/main.go
https://github.com/charmbracelet/bubbletea/blob/main/examples/table/main.go

- Do not mutate the *model in a goroutine (cmd), you risk data race.
  Only do work in goroutine (cmd) and return the values as Msg.
- Do not mutate the model in the View() method, it's a value-reciever method.
