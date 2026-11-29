# Notes

### Sources

- https://github.com/cenkalti/rain
- https://github.com/charmbracelet/lipgloss
- https://github.com/charmbracelet/bubbletea

### Tips:

- Do not mutate a reference to a *model in a goroutine (cmd), you risk data race.  
  Only do work in goroutine (cmd) and return the values as `tea.Msg`.

- Do not mutate the model in the `View()`, it's a value-reciever method.  
  Only mutate the model in the `Update()` method.
