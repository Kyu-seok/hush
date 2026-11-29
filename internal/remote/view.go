package remote

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Kyu-seok/hush/internal/adjust"
)

// keyHint lists the keys. Plain ASCII, so it lines up in every terminal.
const keyHint = "+/- volume   m mute   q quit"

var (
	deviceStyle = lipgloss.NewStyle().Bold(true)
	hintStyle   = lipgloss.NewStyle().Faint(true)
	errorStyle  = lipgloss.NewStyle().Bold(true)
	muteStyle   = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Width(muteWidth).Height(muteHeight).
			Align(lipgloss.Center)
	buttonStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Height(buttonRows).
			Align(lipgloss.Center)
)

// Button labels. The minus is an ASCII hyphen: U+2212 is ambiguous-width and
// may draw two cells wide in some terminals, which would put the label off
// its hit region.
const (
	minusLabel = "-"
	plusLabel  = "+"
	quitLabel  = "✕"
)

// button draws a bordered button exactly r's size with label in the middle.
func button(r Rect, label string) string {
	return buttonStyle.Width(r.W).Height(r.H).Render(label)
}

// View implements tea.Model. It draws every control at the place the layout
// gives it, on a canvas exactly the terminal's size, so nothing overflows.
func (m Model) View() tea.View {
	var v tea.View
	v.AltScreen = true
	// Cell motion with SGR encoding: the mouse mode mosh and herdr pass on.
	v.MouseMode = tea.MouseModeCellMotion
	if m.width <= 0 || m.height <= 0 {
		return v
	}
	l := m.Layout()
	layers := []*lipgloss.Layer{
		place(l.Rect(DeviceName), deviceStyle.Render(ansi.Truncate(m.state.Device, l.Rect(DeviceName).W, "..."))),
		place(l.Rect(VolumeNumber), bigNumber(m.state.Volume)),
		place(l.Rect(VolumeBar), volumeBar(m.state.Volume, l.Rect(VolumeBar))),
		place(l.Rect(MuteButton), m.muteButton()),
		place(l.Rect(MinusButton), button(l.Rect(MinusButton), minusLabel)),
		place(l.Rect(PlusButton), button(l.Rect(PlusButton), plusLabel)),
		place(l.Rect(QuitButton), button(l.Rect(QuitButton), quitLabel)),
	}
	hint := hintStyle.Render(ansi.Truncate(keyHint, l.Rect(KeyHint).W, ""))
	if m.err != nil {
		hint = errorStyle.Render(ansi.Truncate("hush: "+m.err.Error(), l.Rect(KeyHint).W, "..."))
	}
	layers = append(layers, place(l.Rect(KeyHint), hint))

	canvas := lipgloss.NewCanvas(m.width, m.height)
	canvas.Compose(lipgloss.NewCompositor(layers...))
	v.SetContent(canvas.Render())
	return v
}

func place(r Rect, content string) *lipgloss.Layer {
	return lipgloss.NewLayer(content).X(r.X).Y(r.Y)
}

// volumeBar draws the Volume bar r.W cells wide and r.H rows tall, filled in
// proportion to the Volume.
func volumeBar(volume int, r Rect) string {
	filled := (adjust.Clamp(volume)*r.W + 50) / 100
	row := strings.Repeat("█", filled) + strings.Repeat("░", r.W-filled)
	rows := make([]string, r.H)
	for i := range rows {
		rows[i] = row
	}
	return strings.Join(rows, "\n")
}

func (m Model) muteButton() string {
	if m.state.Muted {
		return muteStyle.Reverse(true).Render("MUTED")
	}
	return muteStyle.Render("MUTE")
}
