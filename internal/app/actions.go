package app

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

type clearStatusMsg struct{ id int }

func (m *model) resizeTable(total int) {
	const cellPad = 2                           // cells padding (0, 1)
	frame := baseStyle.GetHorizontalFrameSize() // border + padding + margin

	fixed, cols := 0, m.table.Columns()
	for _, c := range cols[1:] {
		fixed += c.Width
	}
	overhead := frame + len(cols)*cellPad

	cols[0].Width = max(total-overhead-fixed, 10) // 10 = minimum for the fluid column
	m.table.SetColumns(cols)
	m.table.SetWidth(total - frame)
}

func (m model) selected() (*torrent.Torrent, bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.torrents) {
		return nil, false
	}
	return m.torrents[i], true
}

func (m *model) toggleFocus() tea.Cmd {
	if m.table.Focused() {
		m.table.Blur()
		m.keys.inputFocused = true
		return m.input.Focus()
	}
	m.table.Focus()
	m.input.Blur()
	m.keys.inputFocused = false
	return nil
}

func truncate(s string, length int) string {
	if length > len(s) {
		return s
	}
	return strings.TrimSpace(s[:length])
}

// setStatus shows a message and schedules its own clear.
func (m *model) flashStatus(s string, d time.Duration) tea.Cmd {
	m.statusID++
	m.status = s
	return tea.Tick(d, func(time.Time) tea.Msg {
		return clearStatusMsg{id: m.statusID}
	})
}

func (m *model) resizeElems(w, h int) {
	m.width, m.height = w, h
	tableHeight := min(maxTableHeight, m.height-6)
	m.table.SetHeight(tableHeight)
	tableWidth := min(maxTableWidth, m.width-6)
	m.resizeTable(tableWidth)
	m.help.SetWidth(tableWidth)
	m.input.SetWidth(max(tableWidth-6, 1)) // account for cell padding
}
