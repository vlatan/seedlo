package app

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:

		// Pending torrent data deletion
		if m.pending != nil {
			switch {
			case key.Matches(msg, m.keys.approve):
				cmd = m.removeDataCmd()
				m.pending = nil
				m.status = ""
				return m, cmd
			case key.Matches(msg, m.keys.cancel):
				m.pending = nil
				m.status = ""
				return m, nil
			}
			return m, nil // swallow all other keys while confirming
		}

		// Global keys
		switch {
		case key.Matches(msg, m.keys.help):
			m.help.ShowAll = !m.help.ShowAll
			return m, nil
		case key.Matches(msg, m.keys.toggleFocus):
			m.help.ShowAll = false
			cmd = m.toggleFocus()
			return m, cmd
		case key.Matches(msg, m.keys.quit):
			if m.quitting {
				return m, nil
			}
			m.quitting = true
			return m, tea.Batch(m.spinner.Tick, m.exitCmd)
		}

		// Focused input keys
		if m.input.Focused() && key.Matches(msg, m.keys.add) {
			return m, m.addCmd
		}

		// Focused table and selected row
		if tor, ok := m.selected(); ok && m.table.Focused() {
			switch {
			case key.Matches(msg, m.keys.stop):
				return m, stopCmd(tor)
			case key.Matches(msg, m.keys.start):
				return m, startCmd(tor)
			case key.Matches(msg, m.keys.remove):
				return m, m.removeCmd(tor)
			case key.Matches(msg, m.keys.removeData):
				m.pending = tor // save pointer to pending torrent
				m.statusID++    // orphan any previous status
				name := truncate(tor.Name(), 30) + "..."
				m.status = fmt.Sprintf("Delete %q and its files? [y/N]", name)
				return m, nil
			}
		}

	// Set widths/heights for the elements
	case tea.WindowSizeMsg:
		m.resizeElems(msg.Width, msg.Height)
	case tickMsg:
		if m.quitting {
			return m, nil
		}
		return m, m.updateTorrentsCmd()
	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case updateTorrentsMsg:
		m.torrents = msg.torrents
		m.table.SetRows(msg.rows)
		return m, tickCmd() // arm a tick after each rows update
	case statusMsg:
		m.err = nil
		if msg.resetInput {
			m.input.Reset()
		}
		cmd = m.flashStatus(msg.status, 5*time.Second)
		return m, cmd
	case clearStatusMsg:
		if msg.id == m.statusID {
			m.status = ""
		}
	case errMsg:
		m.err = msg
		m.status = ""
	case exitMsg:
		return m, tea.Quit
	}

	// Update input or table for each key press,
	// or msg that was not caught above
	if m.table.Focused() {
		m.table, cmd = m.table.Update(msg)
	} else {
		m.input, cmd = m.input.Update(msg)
	}

	return m, cmd
}
