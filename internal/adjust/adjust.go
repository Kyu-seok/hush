// Package adjust changes the Volume and Mute of the current Output device
// through the audio port. Commands and the Remote share it, so both read the
// state fresh, clamp the same way and report a Fixed-volume device or a
// device without Mute the same way.
package adjust

import (
	"fmt"

	"github.com/Kyu-seok/hush/internal/audio"
)

// Step is how much one up or down action changes the Volume: the up and down
// Commands given no N, the Remote's keys and its [ - ] and [ + ] buttons.
const Step = 5

// Clamp limits a Volume to 0–100.
func Clamp(volume int) int {
	return min(max(volume, 0), 100)
}

// Up returns a Volume change that raises the Volume by n, clamped to 0–100.
// Any n saturates: one past 100 already reaches the top from 0, so a huge n
// can't overflow and wrap round. A negative n changes nothing.
func Up(n int) func(current int) int {
	return func(current int) int { return Clamp(current + Clamp(n)) }
}

// Down returns a Volume change that lowers the Volume by n, clamped to 0–100.
// Like Up, any n saturates.
func Down(n int) func(current int) int {
	return func(current int) int { return Clamp(current - Clamp(n)) }
}

// To returns a Volume change that sets the Volume to volume, clamped to 0–100.
func To(volume int) func(current int) int {
	return func(int) int { return Clamp(volume) }
}

// Get reads the current Volume. On a Fixed-volume device, whose Volume means
// nothing, it fails with audio.ErrVolumeFixed, naming the device.
func Get(port audio.Port) (int, error) {
	s, err := port.State()
	if err != nil {
		return 0, err
	}
	if !s.VolumeSettable {
		return 0, fmt.Errorf("%w (%s)", audio.ErrVolumeFixed, s.Device)
	}
	return s.Volume, nil
}

// Volume reads the current Volume, then sets it to next(current). On a
// Fixed-volume device it fails with audio.ErrVolumeFixed, naming the device.
func Volume(port audio.Port, next func(current int) int) error {
	current, err := Get(port)
	if err != nil {
		return err
	}
	return port.SetVolume(next(current))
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
