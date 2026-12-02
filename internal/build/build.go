package build

import (
	"runtime/debug"
	"strings"
)

// Version is set at build time
var version = "dev"

// String returns the best available version.
func Version() string {
	if version != "dev" {
		return version
	}
	// Fallback for `go install ...@vX.Y.Z` and builds from a clone.
	if bi, ok := debug.ReadBuildInfo(); ok {
		v := bi.Main.Version
		if v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v") // match GoReleaser's format
		}
	}
	return version
}
