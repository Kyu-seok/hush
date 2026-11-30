// Package version holds hush's version. A release build injects it from the
// git tag with
//
//	go build -ldflags "-X github.com/Kyu-seok/hush/internal/version.Version=v1.0.0"
//
// and `go install github.com/Kyu-seok/hush@v1.0.0` needs no flags: String
// falls back to the module version Go records in the binary.
package version

import (
	"regexp"
	"runtime/debug"
)

// Version is "dev" unless injected at build time.
var Version = "dev"

// String is the version hush reports.
func String() string {
	module := ""
	if info, ok := debug.ReadBuildInfo(); ok {
		module = info.Main.Version
	}
	return Resolve(Version, module)
}

var (
	release = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	pseudo  = regexp.MustCompile(`\d{14}-[0-9a-f]{12}$`)
)

// Resolve picks the version to report from the injected Version and the main
// module's version as recorded by the Go toolchain. An injected version wins.
// Otherwise only a release tag counts: pseudo-versions (untagged commits),
// dirty checkouts and "(devel)" all report "dev".
func Resolve(injected, module string) string {
	if injected != "dev" {
		return injected
	}
	if release.MatchString(module) && !pseudo.MatchString(module) {
		return module
	}
	return "dev"
}
