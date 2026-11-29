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
	// disabledStyle greys out a control that does nothing on this Output
	// device. Faint plus bright black reads as grey on light and dark
	// backgrounds alike.
	disabledStyle = lipgloss.NewStyle().Faint(true).Foreground(lipgloss.BrightBlack)
	muteStyle     = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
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

// button draws control c as a bordered button exactly its rectangle's size
// with label in the middle, greyed out when c is disabled.
func button(l Layout, c Control, label string) string {
	r := l.Rect(c)
	style := buttonStyle.Width(r.W).Height(r.H)
	if !l.Enabled(c) {
		style = greyedOut(style)
	}
	return style.Render(label)
}

// greyedOut greys out a bordered control, its border included.
func greyedOut(style lipgloss.Style) lipgloss.Style {
	return style.Inherit(disabledStyle).BorderForeground(lipgloss.BrightBlack)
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
	draw := map[Control]func() string{
		DeviceName:   func() string { return deviceStyle.Render(ansi.Truncate(m.state.Device, l.Rect(DeviceName).W, "...")) },
		VolumeNumber: func() string { return m.volumeNumber(l) },
		VolumeBar:    func() string { return m.volumeBar(l) },
		MuteButton:   func() string { return m.muteButton(l) },
		MinusButton:  func() string { return button(l, MinusButton, minusLabel) },
		PlusButton:   func() string { return button(l, PlusButton, plusLabel) },
		QuitButton:   func() string { return button(l, QuitButton, quitLabel) },
		KeyHint:      func() string { return m.keyHint(l) },
	}
	// Only the controls the layout has room for are drawn: the too-small
	// view has no buttons.
	var layers []*lipgloss.Layer
	for c := range numControls {
		if r := l.Rect(c); !r.Empty() {
			layers = append(layers, place(r, draw[c]()))
		}
	}

	canvas := lipgloss.NewCanvas(m.width, m.height)
	canvas.Compose(lipgloss.NewCompositor(layers...))
	v.SetContent(canvas.Render())
	return v
}

// keyHint is the key hint, the "pane too small" hint, or the last failure
// talking to the audio port.
func (m Model) keyHint(l Layout) string {
	w := l.Rect(KeyHint).W
	if m.err != nil {
		return errorStyle.Render(ansi.Truncate("hush: "+m.err.Error(), w, "..."))
	}
	if l.Variant() == TooSmall {
		return hintStyle.Render(ansi.Truncate(tooSmallHint, w, ""))
	}
	return hintStyle.Render(ansi.Truncate(keyHint, w, ""))
}

func place(r Rect, content string) *lipgloss.Layer {
	return lipgloss.NewLayer(content).X(r.X).Y(r.Y)
}

// volumeBar draws the Volume bar r.W cells wide and r.H rows tall, filled in
// proportion to the Volume the way a tap reads it (see barFill).
func volumeBar(volume int, r Rect) string {
	filled := barFill(adjust.Clamp(volume), r.W)
	row := strings.Repeat("█", filled) + strings.Repeat("░", r.W-filled)
	rows := make([]string, r.H)
	for i := range rows {
		rows[i] = row
	}
	return strings.Join(rows, "\n")
}

// muteButton is MUTE, inverted MUTED while Mute is on, or a grey MUTE when
// the Output device has no Mute.
func (m Model) muteButton(l Layout) string {
	r := l.Rect(MuteButton)
	muteStyle := muteStyle.Width(r.W).Height(r.H)
	if !l.Enabled(MuteButton) {
		return greyedOut(muteStyle).Render("MUTE")
	}
	if m.state.Muted {
		return muteStyle.Reverse(true).Render("MUTED")
	}
	return muteStyle.Render("MUTE")
}

// volumeNumber is the Volume as large digits, or "volume fixed by device" in
// grey when the Output device is a Fixed-volume device.
func (m Model) volumeNumber(l Layout) string {
	r := l.Rect(VolumeNumber)
	switch {
	case l.Variant() == TooSmall:
		text := ansi.Truncate(tooSmallVolumeText(m.state), r.W, "")
		if !l.Enabled(VolumeNumber) {
			return disabledStyle.Render(text)
		}
		return text
	case !l.Enabled(VolumeNumber) && r.H > 1:
		// Wrapped over the rows the layout gives it.
		return disabledStyle.Width(r.W).MaxHeight(r.H).Align(lipgloss.Center).Render(fixedNotice)
	case !l.Enabled(VolumeNumber):
		return disabledStyle.Render(ansi.Truncate(fixedNotice, r.W, "..."))
	}
	return bigNumber(m.state.Volume)
}

// volumeBar is the Volume bar, or an empty grey bar on a Fixed-volume
// device, whose Volume means nothing.
func (m Model) volumeBar(l Layout) string {
	if !l.Enabled(VolumeBar) {
		return disabledStyle.Render(volumeBar(0, l.Rect(VolumeBar)))
	}
	return volumeBar(m.state.Volume, l.Rect(VolumeBar))
}
