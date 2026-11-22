https://github.com/charmbracelet/lipgloss
https://github.com/charmbracelet/bubbletea/tree/main/examples
https://github.com/cenkalti/rain
https://github.com/anacrolix/torrent

- Provide custom dirs
- ListAllTorrents from session does not give the same order always
  We need to maintian our duplicate state, and push 100% to top maybe
- Maybe send gathering torrents stats on tick to cmd and then apply the stats on catched stats message
- When adding new torrent the last column is broken, table resizes
- The stats of the torrents on start are wrong when all torrents are stopped
- Humanize up/down speed
- The cells' content wraps
- Prevent duplicate torrents when adding - probably compare hash
