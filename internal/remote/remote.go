// Package remote is the Remote: hush's full-screen Bubble Tea view over the
// audio port.
package remote

import (
	tea "charm.land/bubbletea/v2"

	"github.com/Kyu-seok/hush/internal/audio"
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
	}
	return m, nil
}

// Layout is the layout for the current terminal size and state: the one the
// view is rendered from.
func (m Model) Layout() Layout {
	return Arrange(m.width, m.height, m.state)
}

// SyncMsg is the sync tick: on it the Remote re-reads the full state from the
// audio port.
type SyncMsg struct{}
