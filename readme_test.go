package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/commands"
)

// The README quotes `hush help` word for word, so its Command list can't
// drift from the Commands that exist.
func TestReadmeQuotesHelpOutput(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := commands.Run([]string{"help"}, &stdout, &stderr, audio.NewFake(audio.Speakers(30, false))); code != 0 {
		t.Fatalf("hush help exited %d: %s", code, stderr.String())
	}
	block := "```\n" + stdout.String() + "```\n"
	if !strings.Contains(string(readme), block) {
		t.Errorf("README.md has no code block quoting `hush help` exactly; it should contain:\n%s", block)
	}
}
