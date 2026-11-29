# Call CoreAudio directly, not osascript

hush reads and writes the Volume, Mute and output device through CoreAudio via cgo, rather than shelling out to `osascript` the way volgo (through itchyny/volume-go) does. osascript costs about 120 ms per call, and a Step needs two calls (read, then write), while the Remote polls continuously and every tap triggers a call. osascript also cannot report the output device's name or whether its volume can be changed, and hush needs both.

## Consequences

Building hush needs cgo: `go install` requires the Xcode Command Line Tools, and binaries must be built on macOS rather than cross-compiled.
