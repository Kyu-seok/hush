// Package remote is the Remote: hush's full-screen Bubble Tea view over the
// audio port.
package remote

import (
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Kyu-seok/hush/internal/adjust"
	"github.com/Kyu-seok/hush/internal/audio"
)

// Model is the Remote's Bubble Tea model.
type Model struct {
	port          audio.Port
	state         audio.State
	err           error // the last failure talking to the audio port, if any
	width, height int
	dragging      bool // a press on the Volume bar is held: motion sets the Volume
	quitting      bool // ✕ was pressed: waiting for its release (or QuitTimeoutMsg) to quit
}

// New returns a Remote over port, showing the port's current state.
func New(port audio.Port) Model {
	m := Model{port: port}
	m.refresh()
	return m
}

// refresh re-reads the full state (Volume, Mute, Output device). On a failure
// it keeps the last state and remembers the error to show it.
func (m *Model) refresh() {
	s, err := m.port.State()
	m.err = err
	if err == nil {
		m.state = s
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return syncTick()
}

// SyncInterval is how often the Remote re-reads the state, so changes made
// elsewhere (the Mac's keyboard, a Command, another app) show up.
const SyncInterval = time.Second

// SyncMsg is the sync tick: on it the Remote re-reads the full state from the
// audio port.
type SyncMsg struct{}

// syncTick schedules the next sync tick. Each tick schedules the one after,
// so there is only ever one pending.
func syncTick() tea.Cmd {
	return tea.Tick(SyncInterval, func(time.Time) tea.Msg { return SyncMsg{} })
}

// QuitTimeout is how long the Remote waits, after a press on ✕, for the
// release before it quits anyway (a press-and-hold).
const QuitTimeout = 300 * time.Millisecond

// QuitTimeoutMsg ends the wait for ✕'s release: on it the Remote quits.
type QuitTimeoutMsg struct{}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.quitting {
		return m.waitToQuit(msg)
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return m.key(msg)
	case tea.MouseClickMsg:
		return m.press(msg.Mouse())
	case tea.MouseMotionMsg:
		// A drag ends for good if the bar goes disabled under it (the Output
		// device turned Fixed-volume), so it can't jump a later device.
		m.dragging = m.dragging && m.Layout().Enabled(VolumeBar)
		if m.dragging {
			m.setFromBar(msg.Mouse().X)
		}
	case tea.MouseReleaseMsg:
		// Another button letting go, like a right click mid-drag, doesn't end
		// the drag.
		if leftRelease(msg.Mouse()) {
			m.dragging = false
		}
	case SyncMsg:
		m.refresh()
		return m, syncTick()
	}
	// Anything else, including pasted text (tea.PasteMsg), is ignored:
	// Moshi binds double-tap to paste.
	return m, nil
}

// key handles a key press. The Volume keys follow volgo; enter and esc
// deliberately do nothing, so a stray tap on a phone keyboard can't quit.
func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k", "l", "=", "+", "right":
		m.stepUp()
	case "down", "j", "h", "-", "left":
		m.stepDown()
	case "m":
		m.toggleMute()
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

// press handles a mouse press. Controls act on press, not release, so they
// work whether Moshi sends a quick tap or a press-and-hold; a held press
// sends no more presses, so nothing repeats. Only the left button counts:
// any other press is ignored entirely, so it can't end a drag either.
func (m Model) press(mouse tea.Mouse) (tea.Model, tea.Cmd) {
	if mouse.Button != tea.MouseLeft {
		return m, nil
	}
	m.dragging = false
	l := m.Layout()
	c, ok := l.At(mouse.X, mouse.Y)
	if !ok || !l.Enabled(c) {
		return m, nil
	}
	switch c {
	case MinusButton:
		m.stepDown()
	case PlusButton:
		m.stepUp()
	case MuteButton:
		m.toggleMute()
	case QuitButton:
		// ✕ acts on press, but the terminal is restored only once the
		// finger lifts: a release that came after mouse reporting was off
		// would print at the shell prompt. A press-and-hold may never send
		// its release in time, so a timeout quits anyway.
		m.quitting = true
		return m, tea.Tick(QuitTimeout, func(time.Time) tea.Msg { return QuitTimeoutMsg{} })
	case VolumeBar:
		m.dragging = true
		m.setFromBar(mouse.X)
	}
	return m, nil
}

// waitToQuit handles a message after a press on ✕: the left release (or one
// that doesn't name its button) or the timeout quits, as do q and ctrl+c.
// Everything else is ignored: the Remote is on its way out.
func (m Model) waitToQuit(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseReleaseMsg:
		if leftRelease(msg.Mouse()) {
			return m, tea.Quit
		}
	case QuitTimeoutMsg:
		return m, tea.Quit
	case tea.KeyPressMsg:
		if s := msg.String(); s == "q" || s == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	}
	return m, nil
}

// stepUp, stepDown and toggleMute are what the keys and the buttons share.
func (m *Model) stepUp()     { m.act(adjust.Volume(m.port, adjust.Up(adjust.Step))) }
func (m *Model) stepDown()   { m.act(adjust.Volume(m.port, adjust.Down(adjust.Step))) }
func (m *Model) toggleMute() { m.act(adjust.Mute(m.port, adjust.Toggle)) }

// leftRelease reports whether a release is the left button letting go: one
// that says so (SGR), or one that doesn't say which button (the X10
// fallback).
func leftRelease(mouse tea.Mouse) bool {
	return mouse.Button == tea.MouseLeft || mouse.Button == tea.MouseNone
}

// setFromBar sets the Volume from column x on the Volume bar, the way a press
// or drag there does. Only the column counts, so a finger that drifts off the
// bar's rows mid-drag still steers it, and columns past either end clamp.
func (m *Model) setFromBar(x int) {
	m.act(adjust.Volume(m.port, adjust.To(BarVolume(m.Layout().Rect(VolumeBar), x))))
}

// act records the result of a change and re-reads the state so the view
// shows it at once. A Fixed-volume device or a device without Mute is not a
// failure: the control just does nothing there.
func (m *Model) act(err error) {
	m.refresh()
	if err != nil && !errors.Is(err, audio.ErrVolumeFixed) && !errors.Is(err, audio.ErrMuteUnsupported) && m.err == nil {
		m.err = err
	}
}

// Layout is the layout for the current terminal size and state: the one the
// view is rendered from.
func (m Model) Layout() Layout {
	return Arrange(m.width, m.height, m.state)
}

// Run opens the Remote over port in the terminal and returns when it quits.
// Bubble Tea restores the terminal on the way out.
func Run(port audio.Port) error {
	_, err := tea.NewProgram(New(port)).Run()
	return err
}
