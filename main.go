// Command hush is a touch-friendly terminal volume control for macOS.
package main

import (
	"fmt"
	"os"

	"github.com/Kyu-seok/hush/internal/commands"
	"github.com/Kyu-seok/hush/internal/coreaudio"
	"github.com/Kyu-seok/hush/internal/remote"
)

func main() {
	port := coreaudio.New()
	if len(os.Args) == 1 {
		// hush with no arguments opens the Remote.
		if err := remote.Run(port); err != nil {
			fmt.Fprintf(os.Stderr, "hush: %v\n", err)
			os.Exit(1)
		}
		return
	}
	os.Exit(commands.Run(os.Args[1:], os.Stdout, os.Stderr, port))
}
