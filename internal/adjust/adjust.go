// Package adjust changes the Volume and Mute of the current Output device
// through the audio port. Commands and the Remote share it, so both read the
// state fresh, clamp the same way and report a Fixed-volume device or a
// device without Mute the same way.
package adjust

import (
	"fmt"

	"github.com/Kyu-seok/hush/internal/audio"
)

// Clamp limits a Volume to 0–100.
func Clamp(volume int) int {
	return min(max(volume, 0), 100)
}

// By returns a Volume change of delta (negative lowers it), clamped to 0–100.
func By(delta int) func(current int) int {
	return func(current int) int { return Clamp(current + delta) }
}

// To returns a Volume change that sets the Volume to volume, clamped to 0–100.
func To(volume int) func(current int) int {
	return func(int) int { return Clamp(volume) }
}

// Volume reads the current Volume, then sets it to next(current). On a
// Fixed-volume device it fails with audio.ErrVolumeFixed, naming the device.
func Volume(port audio.Port, next func(current int) int) error {
	s, err := port.State()
	if err != nil {
		return err
	}
	if !s.VolumeSettable {
		return fmt.Errorf("%w (%s)", audio.ErrVolumeFixed, s.Device)
	}
	return port.SetVolume(next(s.Volume))
}

// Mute reads the current Mute, then sets it to next(current). The Volume is
// left alone. When the Output device has no Mute it fails with
// audio.ErrMuteUnsupported, naming the device.
func Mute(port audio.Port, next func(muted bool) bool) error {
	s, err := port.State()
	if err != nil {
		return err
	}
	if !s.MuteSupported {
		return fmt.Errorf("%w (%s)", audio.ErrMuteUnsupported, s.Device)
	}
	return port.SetMute(next(s.Muted))
}

// Toggle flips Mute.
func Toggle(muted bool) bool { return !muted }
