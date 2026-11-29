# Go with Bubble Tea

hush is written in Go using Bubble Tea and Lip Gloss, with a click-zone library to map taps to on-screen buttons. Rust with ratatui was a real alternative: its layout rectangles make hit-testing slightly cleaner, and it has maintained CoreAudio bindings. We chose Go because hush is small (one Volume, one Mute, a few buttons), a working cgo CoreAudio prototype already ran on the target Mac, and volgo is a reference in the same stack. Nothing in the requirements favoured Rust decisively.
