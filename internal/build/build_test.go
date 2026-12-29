package build

import (
	"runtime/debug"
	"testing"
)

func TestVersion(t *testing.T) {

	tests := []struct {
		name    string
		ldflags string // value of the version variable
		module  string // bi.Main.Version - module version
		noInfo  bool   // ReadBuildInfo reporst ok=false
		want    string
	}{
		{name: "valid ldflags", ldflags: "1.2.3", module: "v9.9.9", want: "1.2.3"},
		{name: "empty ldflags, falls back to module", ldflags: "", module: "v9.9.9", want: "9.9.9"},
		{name: "empty ldflags, devel", ldflags: "", module: "(devel)", want: "dev"},
		{name: "empty ldflags, no build info", ldflags: "", noInfo: true, want: "dev"},
		{name: "tagged module", ldflags: "dev", module: "v1.2.3", want: "1.2.3"},
		{name: "empty module version", ldflags: "dev", module: "", want: "dev"},
		{name: "no build info", ldflags: "dev", noInfo: true, want: "dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldVersion, oldRead := version, readBuildInfo
			t.Cleanup(func() { version, readBuildInfo = oldVersion, oldRead })

			version = tt.ldflags
			readBuildInfo = func() (*debug.BuildInfo, bool) {
				if tt.noInfo {
					return nil, false
				}
				return &debug.BuildInfo{Main: debug.Module{Version: tt.module}}, true
			}

			if got := Version(); got != tt.want {
				t.Errorf("Version() = %q, want = %q", got, tt.want)
			}
		})

	}

}
