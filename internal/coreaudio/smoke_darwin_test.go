//go:build darwin && coreaudio_smoke

package coreaudio_test

import (
	"testing"

	"github.com/Kyu-seok/hush/internal/coreaudio"
)

// TestReadState reads the real Output device's state without writing.
// Run with: go test -tags coreaudio_smoke ./internal/coreaudio
func TestReadState(t *testing.T) {
	s, err := coreaudio.New().State()
	if err != nil {
		t.Fatal(err)
	}
	if s.Device == "" || s.Volume < 0 || s.Volume > 100 {
		t.Fatalf("implausible state %+v", s)
	}
	t.Logf("%+v", s)
}
