// Package remote is the Remote: hush's full-screen Bubble Tea view over the
// audio port.
package remote

import (
	"errors"

	tea "charm.land/bubbletea/v2"

	"github.com/Kyu-seok/hush/internal/adjust"
	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/commands"
)

// Model is the Remote's Bubble Tea model.
type Model struct {
	port          audio.Port
	state         audio.State
	err           error // the last failure talking to the audio port, if any
	width, height int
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
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	return m, nil
}

// key handles a key press. The Volume keys follow volgo; enter and esc
// deliberately do nothing, so a stray tap on a phone keyboard can't quit.
func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k", "l", "=", "+", "right":
		m.act(adjust.Volume(m.port, adjust.By(+commands.Step)))
	case "down", "j", "h", "-", "left":
		m.act(adjust.Volume(m.port, adjust.By(-commands.Step)))
	case "m":
		m.act(adjust.Mute(m.port, adjust.Toggle))
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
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

// SyncMsg is the sync tick: on it the Remote re-reads the full state from the
// audio port.
type SyncMsg struct{}
