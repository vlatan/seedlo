package app

import (
	"strings"

	"github.com/cenkalti/rain/v2/torrent"
)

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
	if i >= len(m.torrents) {
		return nil, false
	}
	return m.torrents[i], true
}

func truncate(s string, length int) string {
	if length <= 0 {
		return ""
	}
	if length > len(s) {
		return s
	}
	return strings.TrimSpace(s[:length])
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
