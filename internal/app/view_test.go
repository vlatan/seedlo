package app

import (
	"errors"
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/cenkalti/rain/v2/torrent"
)

func normalizeBlock(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, "\n")
}

func TestViewQuitting(t *testing.T) {
	m := newModel(nil, nil)
	m.quitting = true
	m.width, m.height = 120, 40

	v := m.View()
	if got, want := v.AltScreen, true; got != want {
		t.Errorf("AltScreen = %v, want %v", got, want)
	}
	if want := "Exiting, please wait"; !strings.Contains(v.Content, want) {
		t.Errorf("content contains %q = %v, want %v", want, false, true)
	}
}

func TestView(t *testing.T) {
	tests := []struct {
		name            string
		setup           func(m *model)
		wantTableColor  color.Color
		wantInputColor  color.Color
		wantStatus      string
		wantStatusColor color.Color
		notContains     []string
	}{
		{
			name:           "input focused (default)",
			wantTableColor: blurredColor,
			wantInputColor: focusedColor,
		},
		{
			name:           "table focused",
			setup:          func(m *model) { m.table.Focus() },
			wantTableColor: focusedColor,
			wantInputColor: blurredColor,
		},
		{
			name:            "status ok",
			setup:           func(m *model) { m.status = "idle" },
			wantTableColor:  blurredColor,
			wantInputColor:  focusedColor,
			wantStatus:      "[OK] idle",
			wantStatusColor: infoColor,
			notContains:     []string{"[WARN]"},
		},
		{
			name: "error warn",
			setup: func(m *model) {
				m.err = errors.New("boom")
				m.status = "idle"
			},
			wantTableColor:  blurredColor,
			wantInputColor:  focusedColor,
			wantStatus:      "[WARN] boom",
			wantStatusColor: warnColor,
			notContains:     []string{"[OK] idle"},
		},
		{
			name: "pending danger wins",
			setup: func(m *model) {
				m.pending = &torrent.Torrent{}
				m.status = "checking peers"
				m.err = errors.New("boom")
			},
			wantTableColor:  blurredColor,
			wantInputColor:  focusedColor,
			wantStatus:      "checking peers",
			wantStatusColor: dangerColor,
			notContains:     []string{"[WARN] boom", "[OK] checking peers"},
		},
		{
			name:           "no status",
			wantTableColor: blurredColor,
			wantInputColor: focusedColor,
			notContains:    []string{"[OK] ", "[WARN] "},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.width, m.height = 120, 40
			if tt.setup != nil {
				tt.setup(&m)
			}

			v := m.View()
			if got, want := v.AltScreen, true; got != want {
				t.Errorf("AltScreen = %v, want %v", got, want)
			}
			if want := "seedlo"; !strings.Contains(v.Content, want) {
				t.Errorf("content contains %q = %v, want %v", want, false, true)
			}
			if want := m.version; !strings.Contains(v.Content, want) {
				t.Errorf("content contains %q = %v, want %v", want, false, true)
			}

			normalized := normalizeBlock(v.Content)

			table := baseStyle.BorderForeground(tt.wantTableColor).Render(m.table.View())
			tableWidth := lipgloss.Width(table)
			if want := normalizeBlock(table); !strings.Contains(normalized, want) {
				t.Errorf(
					"content contains table with border color %v = %v, want %v",
					tt.wantTableColor, false, true,
				)
			}

			inputBox := baseStyle.BorderForeground(tt.wantInputColor).
				Width(tableWidth).
				Padding(0, 1).
				Render(m.input.View())
			if want := normalizeBlock(inputBox); !strings.Contains(normalized, want) {
				t.Errorf(
					"content contains input with border color %v = %v, want %v",
					tt.wantInputColor, false, true,
				)
			}

			if tt.wantStatus != "" {
				wantLine := normalizeBlock(statusStyle.
					Foreground(tt.wantStatusColor).
					Width(tableWidth).
					Render(tt.wantStatus))
				if !strings.Contains(normalized, wantLine) {
					t.Errorf(
						"content contains status line %q = %v, want %v",
						tt.wantStatus, false, true,
					)
				}
			}

			for _, s := range tt.notContains {
				if strings.Contains(v.Content, s) {
					t.Errorf("content contains %q = %v, want %v", s, true, false)
				}
			}
		})
	}
}
