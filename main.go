// Command hush is a touch-friendly terminal volume control for macOS.
package main

import (
	"os"

	"github.com/Kyu-seok/hush/internal/commands"
	"github.com/Kyu-seok/hush/internal/coreaudio"
)

func main() {
	os.Exit(commands.Run(os.Args[1:], os.Stdout, os.Stderr, coreaudio.New()))
}
