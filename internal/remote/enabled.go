package remote

import "github.com/Kyu-seok/hush/internal/audio"

// fixedNotice is shown in place of the Volume number on a Fixed-volume
// device. It matches the Commands' wording (audio.ErrVolumeFixed).
var fixedNotice = audio.ErrVolumeFixed.Error()

// Enabled reports whether control c does anything for an Output device in
// state s. A disabled control is drawn greyed out and must ignore keys and
// taps: the Volume number and bar (and the − / + buttons) on a Fixed-volume
// device, MUTE on a device without Mute. Rendering and hit-testing both
// decide from this, through Layout.Enabled.
func Enabled(c Control, s audio.State) bool {
	switch c {
	case VolumeNumber, VolumeBar, MinusButton, PlusButton:
		return s.VolumeSettable
	case MuteButton:
		return s.MuteSupported
	}
	return true
}

// Enabled reports whether control c does anything in this layout's state
// (see the Enabled function). Hit-testing must skip a disabled control.
func (l Layout) Enabled(c Control) bool {
	if c < 0 || c >= numControls {
		return false
	}
	return !l.disabled[c]
}
