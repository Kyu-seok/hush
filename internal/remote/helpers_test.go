package remote_test

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/remote"
)

// remoteUnderTest drives a Remote over a fake audio port through its public
// Update and View, the way Bubble Tea would.
type remoteUnderTest struct {
	t     *testing.T
	fake  *audio.Fake
	model tea.Model
}

// openRemote builds a Remote over a fake in the given state and sends it a
// window size, as Bubble Tea does at startup.
func openRemote(t *testing.T, state audio.State, width, height int) *remoteUnderTest {
	t.Helper()
	fake := audio.NewFake(state)
	r := &remoteUnderTest{t: t, fake: fake, model: remote.New(fake)}
	r.resize(width, height)
	return r
}

// send delivers one message and reports whether the model asked to quit.
// A Cmd that doesn't return at once is a timer (the sync tick, or the wait
// for ✕'s release): it isn't a quit, and its message is left for the test to
// send itself. Sync ticks go through sendTick.
func (r *remoteUnderTest) send(msg tea.Msg) (quit bool) {
	r.t.Helper()
	var cmd tea.Cmd
	r.model, cmd = r.model.Update(msg)
	if cmd == nil {
		return false
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		_, quit = msg.(tea.QuitMsg)
		return quit
	case <-time.After(timerGrace):
		return false
	}
}

// timerGrace is how long send waits for a Cmd before taking it for a timer.
// The Remote's timers are hundreds of milliseconds or more.
const timerGrace = 50 * time.Millisecond

func (r *remoteUnderTest) resize(width, height int) {
	r.t.Helper()
	r.send(tea.WindowSizeMsg{Width: width, Height: height})
}

// sendKey sends a key press by its Bubble Tea name ("up", "ctrl+c", "enter",
// "esc", or a single character such as "k" or "+") and reports whether the
// model asked to quit.
func (r *remoteUnderTest) sendKey(name string) (quit bool) {
	r.t.Helper()
	return r.send(keyPress(r.t, name))
}

// sendPress sends a mouse press of button at column x, row y (0-based, as
// Bubble Tea reports them) and reports whether the model asked to quit.
func (r *remoteUnderTest) sendPress(x, y int, button tea.MouseButton) (quit bool) {
	r.t.Helper()
	return r.send(tea.MouseClickMsg{X: x, Y: y, Button: button})
}

// sendRelease sends a mouse release of button at column x, row y and reports
// whether the model asked to quit.
func (r *remoteUnderTest) sendRelease(x, y int, button tea.MouseButton) (quit bool) {
	r.t.Helper()
	return r.send(tea.MouseReleaseMsg{X: x, Y: y, Button: button})
}

// sendMotion sends mouse motion with button held at column x, row y, the way
// cell motion reports a drag, and reports whether the model asked to quit.
func (r *remoteUnderTest) sendMotion(x, y int, button tea.MouseButton) (quit bool) {
	r.t.Helper()
	return r.send(tea.MouseMotionMsg{X: x, Y: y, Button: button})
}

// tap is a left press and release in the middle of control c, the way a quick
// tap arrives. It reports whether the press or the release made the model
// ask to quit.
func (r *remoteUnderTest) tap(c remote.Control) (quit bool) {
	r.t.Helper()
	x, y := r.centre(c)
	quit = r.sendPress(x, y, tea.MouseLeft)
	if r.sendRelease(x, y, tea.MouseLeft) {
		quit = true
	}
	return quit
}

// centre is the middle cell of control c in the layout the view was rendered
// from. It fails the test if the control has no cells.
func (r *remoteUnderTest) centre(c remote.Control) (x, y int) {
	r.t.Helper()
	rect := r.layout().Rect(c)
	if rect.Empty() {
		r.t.Fatalf("control %v has no cells in the layout", c)
	}
	return rect.X + rect.W/2, rect.Y + rect.H/2
}

// sendPaste sends text the way a bracketed paste arrives, and reports whether
// any of the three messages made the model ask to quit.
func (r *remoteUnderTest) sendPaste(text string) (quit bool) {
	r.t.Helper()
	for _, msg := range []tea.Msg{tea.PasteStartMsg{}, tea.PasteMsg{Content: text}, tea.PasteEndMsg{}} {
		if r.send(msg) {
			quit = true
		}
	}
	return quit
}

// sendTick delivers one sync tick. It checks that the tick re-arms itself
// (returns a Cmd) without running that Cmd, which would sleep.
func (r *remoteUnderTest) sendTick() {
	r.t.Helper()
	var cmd tea.Cmd
	r.model, cmd = r.model.Update(remote.SyncMsg{})
	if cmd == nil {
		r.t.Fatal("sync tick did not schedule the next one")
	}
}

func (r *remoteUnderTest) view() tea.View {
	return r.model.View()
}

// screen is the rendered view as plain text, ANSI stripped.
func (r *remoteUnderTest) screen() string {
	return ansi.Strip(r.view().Content)
}

// screenLines is the plain-text screen split into rows.
func (r *remoteUnderTest) screenLines() []string {
	return strings.Split(r.screen(), "\n")
}

// layout is the layout the view was rendered from.
func (r *remoteUnderTest) layout() remote.Layout {
	return r.model.(remote.Model).Layout()
}

// cells returns the plain text inside a control's rectangle, one string per
// row. It fails the test if the control has no rectangle.
func (r *remoteUnderTest) cells(c remote.Control) []string {
	r.t.Helper()
	rect := r.layout().Rect(c)
	if rect.W <= 0 || rect.H <= 0 {
		r.t.Fatalf("control %v has no cells in the layout", c)
	}
	lines := r.screenLines()
	var rows []string
	for y := rect.Y; y < rect.Y+rect.H; y++ {
		line := ""
		if y < len(lines) {
			line = lines[y]
		}
		rows = append(rows, cut(line, rect.X, rect.W))
	}
	return rows
}

// cut returns w display cells of line starting at cell x, padding with spaces.
// The Remote draws single-width characters only.
func cut(line string, x, w int) string {
	runes := []rune(line)
	var b strings.Builder
	for i := x; i < x+w; i++ {
		if i < len(runes) {
			b.WriteRune(runes[i])
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func keyPress(t *testing.T, name string) tea.KeyPressMsg {
	t.Helper()
	named := map[string]tea.KeyPressMsg{
		"up":     {Code: tea.KeyUp},
		"down":   {Code: tea.KeyDown},
		"left":   {Code: tea.KeyLeft},
		"right":  {Code: tea.KeyRight},
		"enter":  {Code: tea.KeyEnter},
		"esc":    {Code: tea.KeyEscape},
		"space":  {Code: tea.KeySpace, Text: " "},
		"ctrl+c": {Code: 'c', Mod: tea.ModCtrl},
	}
	if k, ok := named[name]; ok {
		return k
	}
	if utf8.RuneCountInString(name) != 1 {
		t.Fatalf("unknown key %q", name)
	}
	r, _ := utf8.DecodeRuneInString(name)
	return tea.KeyPressMsg{Code: r, Text: name}
}

// Layout shapes, as shape reads them.
const (
	tooSmallShape = "too small"
	narrowShape   = "narrow"
	wideShape     = "wide"
)

// shape is which layout the Remote shows, read off the view and the
// rectangles it was drawn from: too small when it says so and draws neither
// the Volume bar nor any button, wide when MUTE is drawn level with the
// Volume bar, narrow when MUTE is drawn below it.
func (r *remoteUnderTest) shape() string {
	r.t.Helper()
	l := r.layout()
	bar, mute := l.Rect(remote.VolumeBar), l.Rect(remote.MuteButton)
	if bar.Empty() || mute.Empty() {
		for _, c := range []remote.Control{remote.VolumeBar, remote.MinusButton, remote.PlusButton, remote.MuteButton, remote.QuitButton} {
			if !l.Rect(c).Empty() {
				r.t.Fatalf("%v is drawn but the Volume bar or MUTE isn't:\n%s", c, r.screen())
			}
		}
		// The hint is cut to the terminal's width, and a one-row terminal has
		// no row for it.
		hint := "pane too small"[:min(len("pane too small"), l.Width)]
		if l.Height >= 2 && !strings.Contains(r.screen(), hint) {
			r.t.Fatalf("no Volume bar or MUTE, and no %q hint:\n%s", hint, r.screen())
		}
		return tooSmallShape
	}
	if !strings.Contains(strings.Join(r.cells(remote.MuteButton), "\n"), "MUTE") {
		r.t.Fatalf("MUTE is not drawn in its place:\n%s", r.screen())
	}
	switch {
	case mute.Y < bar.Y+bar.H && bar.Y < mute.Y+mute.H:
		return wideShape
	case mute.Y >= bar.Y+bar.H:
		return narrowShape
	}
	r.t.Fatalf("MUTE at %+v is above the Volume bar at %+v", mute, bar)
	return ""
}
