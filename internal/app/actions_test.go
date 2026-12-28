package app

import "testing"

func TestResizeElems(t *testing.T) {

	frame := baseStyle.GetHorizontalFrameSize()
	cols := newModel(nil, nil).table.Columns()
	fixed, overhead := 0, frame+len(cols)*2
	for _, c := range cols[1:] {
		fixed += c.Width
	}
	const headerHeight = 2 // newModel header has a rounded bottom border

	tests := []struct {
		name string
		w, h int
	}{
		{"large, caps hit", 200, 60},
		{"normal", 120, 40},
		{"height cap not hit", 80, 12},
		{"small", 20, 10},
		{"zero", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(nil, nil)
			m.resizeElems(tt.w, tt.h)

			tw := min(maxTableWidth, tt.w-6)
			th := min(maxTableHeight, tt.h-6)

			checks := []struct {
				name string
				got  int
				want int
			}{
				{"width", m.width, tt.w},
				{"height", m.height, tt.h},
				{"table height", m.table.Height(), th - headerHeight},
				{"table width", m.table.Width(), tw - frame},
				{"fluid column width", m.table.Columns()[0].Width, max(tw - overhead - fixed, 10)},
				{"help width", m.help.Width(), tw},
				{"input width", m.input.Width(), max(tw - 6, 1)},
			}

			for _, c := range checks {
				if c.got != c.want {
					t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
				}
			}
		})
	}
}
