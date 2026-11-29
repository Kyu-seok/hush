package audio

import (
	"fmt"
	"sync"
)

// Fake is an in-memory audio port for tests. It is safe for concurrent use.
// Tests change its state "externally" with Set, and make calls fail with
// Fail.
type Fake struct {
	mu    sync.Mutex
	state State
	err   error
}

// NewFake returns a Fake whose Output device is in the given state.
func NewFake(s State) *Fake {
	return &Fake{state: s}
}

// BuiltIn is a typical Output device state, the Mac's built-in speakers:
// settable Volume, Mute supported.
func BuiltIn(volume int, muted bool) State {
	return State{Volume: volume, Muted: muted, Device: "MacBook Air Speakers", VolumeSettable: true, MuteSupported: true}
}

// FixedVolume is a Fixed-volume device state, with or without Mute.
func FixedVolume(device string, muteSupported bool) State {
	return State{Device: device, MuteSupported: muteSupported}
}

// Set replaces the state, as if it changed outside hush (the Mac's keyboard,
// another app, or a new Output device).
func (f *Fake) Set(s State) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = s
}

// Fail makes every following call return err; nil makes calls succeed again.
func (f *Fake) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// Current returns the state without going through the port, for assertions.
func (f *Fake) Current() State {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state
}

// State implements Port.
func (f *Fake) State() (State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return State{}, f.err
	}
	return f.state, nil
}

// SetVolume implements Port.
func (f *Fake) SetVolume(volume int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	if !f.state.VolumeSettable {
		return ErrVolumeFixed
	}
	if volume < 0 || volume > 100 {
		return fmt.Errorf("volume %d out of range 0-100", volume)
	}
	f.state.Volume = volume
	return nil
}

// SetMute implements Port.
func (f *Fake) SetMute(muted bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	if !f.state.MuteSupported {
		return ErrMuteUnsupported
	}
	f.state.Muted = muted
	return nil
}
