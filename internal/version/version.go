package version

import "fmt"

// Version information set at build time
var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

// GetVersion returns the full version string
func GetVersion() string {
	return Version
}

// GetFullVersion returns detailed version information
func GetFullVersion() string {
	return fmt.Sprintf("desire-paths version %s (commit: %s, built: %s)", Version, GitCommit, BuildDate)
}
