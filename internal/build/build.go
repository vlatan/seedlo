package build

import (
	"runtime/debug"
	"strings"
)

// version is set at build time
var version = "dev"

// readBuildInfo is replaced in tests
var readBuildInfo = debug.ReadBuildInfo

// Version returns the best available version.
func Version() string {

	if version != "dev" && version != "" {
		return version
	}

	// Fallback for `go install ...@vX.Y.Z` and builds from a clone.
	if bi, ok := readBuildInfo(); ok {
		v := bi.Main.Version
		if v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v") // match GoReleaser's format
		}
	}

	return "dev"
}
