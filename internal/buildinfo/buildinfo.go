// Package buildinfo carries version metadata injected at build time.
package buildinfo

import "fmt"

// These values are overridden with -ldflags "-X ...".
var (
	Version = "0.1.0"
	Commit  = "dev"
	Date    = "unknown"
)

// String returns a human readable version string.
func String() string {
	return fmt.Sprintf("%s (commit %s, built %s)", Version, Commit, Date)
}
