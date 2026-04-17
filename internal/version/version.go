// Package version provides version information for ADE
package version

import (
	"fmt"
	"runtime"
)

var (
	// Version is the current version of ADE
	Version = "2.0.0"
	
	// GitCommit is the git commit hash (set by build flags)
	GitCommit = "unknown"
	
	// BuildDate is the build date (set by build flags)
	BuildDate = "unknown"
	
	// GoVersion is the Go version used to build
	GoVersion = runtime.Version()
	
	// OS is the operating system
	OS = runtime.GOOS
	
	// Arch is the architecture
	Arch = runtime.GOARCH
)

// Info represents version information
type Info struct {
	Version   string `json:"version"`
	GitCommit string `json:"git_commit"`
	BuildDate string `json:"build_date"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// Get returns version information
func Get() Info {
	return Info{
		Version:   Version,
		GitCommit: GitCommit,
		BuildDate: BuildDate,
		GoVersion: GoVersion,
		OS:        OS,
		Arch:      Arch,
	}
}

// String returns a string representation of version info
func (i Info) String() string {
	return fmt.Sprintf("ADE version %s (commit: %s, built: %s, go: %s, os: %s, arch: %s)",
		i.Version, i.GitCommit, i.BuildDate, i.GoVersion, i.OS, i.Arch)
}

// Short returns a short version string
func (i Info) Short() string {
	return fmt.Sprintf("v%s", i.Version)
}

// UserAgent returns a user agent string
func (i Info) UserAgent() string {
	return fmt.Sprintf("ADE/%s (%s; %s)", i.Version, i.OS, i.Arch)
}