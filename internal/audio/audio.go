// Package audio defines the audio port: the one seam between hush and the
// Mac's audio system. Every call acts on whichever Output device is the
// default output at that moment.
package audio

import (
	"errors"
	"fmt"
)

// State is a snapshot of the current Output device.
type State struct {
	// Volume is 0–100. It is meaningless when VolumeSettable is false.
	Volume int
	// Muted is meaningless when MuteSupported is false.
	Muted bool
	// Device is the Output device's name.
	Device string
	// VolumeSettable is false for a Fixed-volume device.
	VolumeSettable bool
	// MuteSupported is false when the Output device has no Mute.
	MuteSupported bool
}

// Port is the audio port over the current Output device.
type Port interface {
	// State reads a fresh snapshot of the current Output device.
	State() (State, error)
	// SetVolume sets the Volume (0–100). It returns ErrVolumeFixed on a
	// Fixed-volume device.
	SetVolume(volume int) error
	// SetMute turns Mute on or off. It returns ErrMuteUnsupported when the
	// Output device has no Mute.
	SetMute(muted bool) error
}

var (
	// ErrVolumeFixed means the Output device is a Fixed-volume device.
	ErrVolumeFixed = errors.New("volume fixed by device")
	// ErrMuteUnsupported means the Output device has no Mute.
	ErrMuteUnsupported = errors.New("mute not supported by device")
)

// CheckVolume returns an error unless volume is a Volume, 0–100. Ports check
// what they are asked to set with it, and Commands what they are given.
func CheckVolume(volume int) error {
	if volume < 0 || volume > 100 {
		return fmt.Errorf("volume %d out of range 0-100", volume)
	}
	return nil
}
