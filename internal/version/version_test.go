package version_test

import (
	"testing"

	"github.com/Kyu-seok/hush/internal/version"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name, injected, module, want string
	}{
		{"injected tag wins", "v0.0.1", "v0.0.2", "v0.0.1"},
		{"go install at a tag", "dev", "v0.0.1", "v0.0.1"},
		{"go install of a prerelease tag", "dev", "v1.2.0-rc.1", "v1.2.0-rc.1"},
		{"untagged local build", "dev", "(devel)", "dev"},
		{"no module version", "dev", "", "dev"},
		{"pseudo-version from an untagged commit", "dev", "v0.0.0-20261130123456-abcdef123456", "dev"},
		{"pseudo-version after a tag", "dev", "v0.0.2-0.20261130123456-abcdef123456", "dev"},
		{"pseudo-version after a prerelease", "dev", "v1.2.0-rc.1.0.20261130123456-abcdef123456", "dev"},
		{"tagged but dirty checkout", "dev", "v0.0.1+dirty", "dev"},
		{"not semver", "dev", "banana", "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := version.Resolve(tt.injected, tt.module); got != tt.want {
				t.Fatalf("Resolve(%q, %q) = %q, want %q", tt.injected, tt.module, got, tt.want)
			}
		})
	}
}
