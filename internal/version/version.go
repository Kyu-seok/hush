// Package version holds hush's version, injected at build time with
//
//	go build -ldflags "-X github.com/Kyu-seok/hush/internal/version.Version=v1.0.0"
package version

// Version is "dev" unless injected at build time.
var Version = "dev"
