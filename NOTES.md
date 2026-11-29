### Sources

- https://github.com/charmbracelet/lipgloss
- bhttps://github.com/cenkalti/rain
- https://github.com/anacrolix/torrent

### Tips:

- Do not mutate a reference to a *model in a goroutine (cmd), you risk data race.
  Only do work in goroutine (cmd) and return the values as `tea.Msg`.

- Do not mutate the model in the `View()` method, it's a value-reciever method.
  Only mutate the model in the `Update()` method.
