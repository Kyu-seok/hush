package remote_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Kyu-seok/hush/internal/adjust"
	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/remote"
)

// buttons are the controls a tap acts on, with the label each one shows.
var buttons = []struct {
	control remote.Control
	label   string
}{
	{remote.MinusButton, "-"},
	{remote.PlusButton, "+"},
	{remote.MuteButton, "MUTE"},
	{remote.QuitButton, "✕"},
}

// allControls is every control the layout places.
var allControls = []remote.Control{
	remote.DeviceName, remote.VolumeNumber, remote.VolumeBar, remote.MuteButton, remote.KeyHint,
	remote.MinusButton, remote.PlusButton, remote.QuitButton,
}

// sizes the button tests run at: every narrow and wide size (see
// layout_test.go).
var sizes = append(append([][2]int{}, narrowSizes...), wideSizes...)

func TestViewTurnsOnCellMotionMouseReporting(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(30, false), 40, 20)
	if got := r.view().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("MouseMode = %v, want cell motion (the mode mosh and herdr pass on)", got)
	}
}

func TestButtonsAreBorderedTargetsAtLeastThreeRowsTall(t *testing.T) {
	for _, size := range sizes {
		r := openRemote(t, audio.BuiltIn(30, false), size[0], size[1])
		for _, b := range buttons {
			rows := r.cells(b.control)
			if len(rows) < 3 {
				t.Errorf("%dx%d: %v is %d rows tall, want at least 3", size[0], size[1], b.control, len(rows))
				continue
			}
			if !strings.Contains(strings.Join(rows[1:len(rows)-1], "\n"), b.label) {
				t.Errorf("%dx%d: %v reads %q, want the label %q inside its border", size[0], size[1], b.control, rows, b.label)
			}
			for _, row := range []string{rows[0], rows[len(rows)-1]} {
				if strings.TrimSpace(row) == "" || strings.Contains(row, b.label) {
					t.Errorf("%dx%d: %v should have a border above and below its label, got %q", size[0], size[1], b.control, rows)
				}
			}
			for _, row := range rows {
				if row[0] == ' ' || row[len(row)-1] == ' ' {
					t.Errorf("%dx%d: %v should have a border left and right, got %q", size[0], size[1], b.control, rows)
					break
				}
			}
		}
		if w := r.layout().Rect(remote.QuitButton).W; w < 5 {
			t.Errorf("%dx%d: ✕ is %d columns wide, want at least 5", size[0], size[1], w)
		}
	}
}

func TestButtonsFitOnScreenAndDoNotOverlapOtherControls(t *testing.T) {
	for _, size := range sizes {
		r := openRemote(t, audio.BuiltIn(100, true), size[0], size[1])
		l := r.layout()
		for _, b := range buttons {
			rect := l.Rect(b.control)
			if rect.X < 0 || rect.Y < 0 || rect.X+rect.W > size[0] || rect.Y+rect.H > size[1] {
				t.Errorf("%dx%d: %v at %+v reaches past the screen", size[0], size[1], b.control, rect)
			}
			for _, c := range allControls {
				if c != b.control && overlap(rect, l.Rect(c)) {
					t.Errorf("%dx%d: %v at %+v overlaps %v at %+v", size[0], size[1], b.control, rect, c, l.Rect(c))
				}
			}
		}
	}
}

func TestLayoutAtFindsTheControlUnderACell(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(30, false), 40, 20)
	l := r.layout()
	for _, c := range allControls {
		rect := l.Rect(c)
		for y := rect.Y; y < rect.Y+rect.H; y++ {
			for x := rect.X; x < rect.X+rect.W; x++ {
				if got, ok := l.At(x, y); !ok || got != c {
					t.Fatalf("At(%d, %d) = %v, %v; want %v (its rect is %+v)", x, y, got, ok, c, rect)
				}
			}
		}
	}
	if c, ok := l.At(-1, -1); ok {
		t.Errorf("At(-1, -1) = %v, want no control", c)
	}
}

func TestMinusAndPlusChangeTheVolumeByOneStepFromAnyCellInside(t *testing.T) {
	tests := []struct {
		control remote.Control
		want    int
	}{
		{remote.MinusButton, 50 - adjust.Step},
		{remote.PlusButton, 50 + adjust.Step},
	}
	for _, size := range sizes {
		for _, tt := range tests {
			rect := openRemote(t, audio.BuiltIn(50, false), size[0], size[1]).layout().Rect(tt.control)
			for y := rect.Y; y < rect.Y+rect.H; y++ {
				for x := rect.X; x < rect.X+rect.W; x++ {
					r := openRemote(t, audio.BuiltIn(50, true), size[0], size[1])
					if r.sendPress(x, y, tea.MouseLeft) {
						t.Errorf("%v press at (%d, %d) quit the Remote", tt.control, x, y)
					}
					if s := r.fake.Current(); s.Volume != tt.want || !s.Muted {
						t.Errorf("%dx%d: %v press at (%d, %d): state %+v, want Volume %d still muted", size[0], size[1], tt.control, x, y, s, tt.want)
					}
				}
			}
		}
	}
}

func TestMinusAndPlusClampAt0And100(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(98, false), 40, 20)
	r.tap(remote.PlusButton)
	r.tap(remote.PlusButton)
	if got := r.fake.Current().Volume; got != 100 {
		t.Errorf("+ twice from 98: Volume = %d, want 100", got)
	}
	r.fake.Set(audio.BuiltIn(3, false))
	r.tap(remote.MinusButton)
	r.tap(remote.MinusButton)
	if got := r.fake.Current().Volume; got != 0 {
		t.Errorf("- twice from 3: Volume = %d, want 0", got)
	}
}

func TestMuteButtonTogglesMuteAndShowsItAtOnce(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	r.tap(remote.MuteButton)
	if s := r.fake.Current(); !s.Muted || s.Volume != 50 {
		t.Fatalf("after tapping MUTE: %+v, want muted at Volume 50", s)
	}
	if !inverted(r.view().Content, "MUTED") {
		t.Error("after tapping MUTE the view should show MUTED inverted without waiting for a sync tick")
	}
	r.tap(remote.MuteButton)
	if s := r.fake.Current(); s.Muted || s.Volume != 50 {
		t.Fatalf("after tapping MUTE twice: %+v, want not muted at Volume 50", s)
	}
}

func TestTappingPlusUpdatesTheViewAtOnce(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	r.tap(remote.PlusButton)
	if got := r.cells(remote.VolumeNumber); got[0] != "███ ███" || got[2] != "███ ███" || got[3] != "  █   █" {
		t.Errorf("after + from 50 the Volume number reads\n%v\nwant 55", got)
	}
}

// ✕ acts on press: it stops taking input at once, but the Remote waits for
// the finger to lift before it quits and restores the terminal, so the
// release can't arrive after mouse reporting is off and print at the prompt.
func TestQuitButtonQuitsWhenThePressIsReleased(t *testing.T) {
	// SGR reports the button on release; the X10 fallback reports none.
	for _, button := range []tea.MouseButton{tea.MouseLeft, tea.MouseNone} {
		for _, size := range sizes {
			r := openRemote(t, audio.BuiltIn(50, false), size[0], size[1])
			x, y := r.centre(remote.QuitButton)
			if r.sendPress(x, y, tea.MouseLeft) {
				t.Errorf("%dx%d: a left press on ✕ quit before its release", size[0], size[1])
			}
			if !r.sendRelease(x, y, button) {
				t.Errorf("%dx%d: the release (%v) after a press on ✕ did not quit the Remote", size[0], size[1], button)
			}
			if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
				t.Errorf("✕ changed the state to %+v", s)
			}
		}
	}
}

// A press-and-hold on ✕ still quits: the Remote stops waiting for the
// release after a short timeout.
func TestQuitButtonQuitsAfterATimeoutWithoutARelease(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	x, y := r.centre(remote.QuitButton)
	r.sendPress(x, y, tea.MouseLeft)
	if !r.send(remote.QuitTimeoutMsg{}) {
		t.Error("the quit timeout after a press on ✕ did not quit the Remote")
	}
}

func TestQAndCtrlCStillQuitWhileWaitingForTheRelease(t *testing.T) {
	for _, key := range []string{"q", "ctrl+c"} {
		r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
		x, y := r.centre(remote.QuitButton)
		r.sendPress(x, y, tea.MouseLeft)
		if !r.sendKey(key) {
			t.Errorf("%q after a press on ✕ did not quit the Remote", key)
		}
	}
}

func TestAQuitTimeoutWithoutAPressOnQuitDoesNothing(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	if r.send(remote.QuitTimeoutMsg{}) {
		t.Error("a quit timeout with no press on ✕ quit the Remote")
	}
}

// Between the press on ✕ and quitting, nothing else acts: not the keys, not
// taps, not a right-button release, not a drag.
func TestAfterAPressOnQuitOtherInputDoesNothing(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	x, y := r.centre(remote.QuitButton)
	r.sendPress(x, y, tea.MouseLeft)
	for _, key := range []string{"up", "down", "m", "+"} {
		if r.sendKey(key) {
			t.Errorf("%q after a press on ✕ quit the Remote", key)
		}
	}
	px, py := r.centre(remote.PlusButton)
	bx, by := r.centre(remote.VolumeBar)
	for _, msg := range []tea.Msg{
		tea.MouseClickMsg{X: px, Y: py, Button: tea.MouseLeft},
		tea.MouseClickMsg{X: bx, Y: by, Button: tea.MouseLeft},
		tea.MouseMotionMsg{X: bx + 3, Y: by, Button: tea.MouseLeft},
		tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseRight},
	} {
		if r.send(msg) {
			t.Errorf("%T %+v after a press on ✕ quit the Remote", msg, msg)
		}
	}
	if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
		t.Errorf("input after a press on ✕ changed the state to %+v", s)
	}
	if !r.sendRelease(x, y, tea.MouseLeft) {
		t.Error("the left release did not quit the Remote")
	}
}

func TestReleaseTriggersNothing(t *testing.T) {
	for _, b := range buttons {
		r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
		x, y := r.centre(b.control)
		if r.sendRelease(x, y, tea.MouseLeft) {
			t.Errorf("a release on %v quit the Remote", b.control)
		}
		if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
			t.Errorf("a release on %v changed the state to %+v", b.control, s)
		}
	}
}

func TestATapTriggersAButtonOnce(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	r.tap(remote.PlusButton)
	if got, want := r.fake.Current().Volume, 50+adjust.Step; got != want {
		t.Errorf("one tap on +: Volume = %d, want %d", got, want)
	}
}

func TestHoldingAPressDoesNotRepeat(t *testing.T) {
	for _, b := range []remote.Control{remote.MinusButton, remote.PlusButton, remote.MuteButton} {
		r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
		x, y := r.centre(b)
		r.sendPress(x, y, tea.MouseLeft)
		after := r.fake.Current()
		// A held finger can wobble: cell motion reports it while the button is down.
		for i := range 5 {
			if r.send(tea.MouseMotionMsg{X: x + i%2, Y: y, Button: tea.MouseLeft}) {
				t.Errorf("holding %v quit the Remote", b)
			}
		}
		r.sendTick()
		r.sendRelease(x, y, tea.MouseLeft)
		if s := r.fake.Current(); s != after {
			t.Errorf("holding %v changed the state again: %+v, want %+v", b, s, after)
		}
	}
}

func TestRightAndMiddlePressesChangeNothing(t *testing.T) {
	for _, button := range []tea.MouseButton{tea.MouseRight, tea.MouseMiddle} {
		for _, b := range buttons {
			r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
			x, y := r.centre(b.control)
			if r.sendPress(x, y, button) {
				t.Errorf("%v press on %v quit the Remote", button, b.control)
			}
			if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
				t.Errorf("%v press on %v changed the state to %+v", button, b.control, s)
			}
		}
	}
}

func TestPressesJustOutsideEachButtonChangeNothing(t *testing.T) {
	for _, size := range sizes {
		l := openRemote(t, audio.BuiltIn(50, false), size[0], size[1]).layout()
		for _, b := range buttons {
			rect := l.Rect(b.control)
			for _, cell := range ring(rect) {
				x, y := cell[0], cell[1]
				if x < 0 || y < 0 || x >= size[0] || y >= size[1] {
					continue
				}
				r := openRemote(t, audio.BuiltIn(50, false), size[0], size[1])
				if r.sendPress(x, y, tea.MouseLeft) {
					t.Errorf("%dx%d: press at (%d, %d), just outside %v, quit the Remote", size[0], size[1], x, y, b.control)
				}
				if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
					t.Errorf("%dx%d: press at (%d, %d), just outside %v, changed the state to %+v", size[0], size[1], x, y, b.control, s)
				}
			}
		}
	}
}

// Presses anywhere that is not a button change nothing: empty space, and the
// controls that only show something. (The Volume bar is left out: tapping it
// sets the Volume.)
func TestPressesOffTheButtonsChangeNothing(t *testing.T) {
	for _, size := range sizes {
		r := openRemote(t, audio.BuiltIn(50, false), size[0], size[1])
		l := r.layout()
		before := r.screen()
		for y := range size[1] {
			for x := range size[0] {
				if c, ok := l.At(x, y); ok && (isButton(c) || c == remote.VolumeBar) {
					continue
				}
				if r.sendPress(x, y, tea.MouseLeft) {
					t.Errorf("%dx%d: press at (%d, %d) quit the Remote", size[0], size[1], x, y)
				}
				r.sendRelease(x, y, tea.MouseLeft)
				if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
					t.Fatalf("%dx%d: press at (%d, %d) changed the state to %+v", size[0], size[1], x, y, s)
				}
			}
		}
		// Rendering at every cell is slow at the larger sizes, so the view is
		// compared once, after every press.
		if r.screen() != before {
			t.Errorf("%dx%d: presses off the buttons changed the view", size[0], size[1])
		}
	}
}

func TestMinusAndPlusOnAFixedVolumeDeviceChangeNothing(t *testing.T) {
	r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	for _, b := range []remote.Control{remote.MinusButton, remote.PlusButton} {
		if r.tap(b) {
			t.Errorf("%v quit the Remote", b)
		}
	}
	if s := r.fake.Current(); s != audio.FixedVolume("DELL U2720Q", true) {
		t.Errorf("state changed to %+v", s)
	}
}

func TestMuteButtonWithoutMuteChangesNothing(t *testing.T) {
	state := audio.State{Volume: 40, Device: "Line Out", VolumeSettable: true}
	r := openRemote(t, state, 40, 20)
	if r.tap(remote.MuteButton) {
		t.Error("MUTE quit the Remote")
	}
	if s := r.fake.Current(); s != state {
		t.Errorf("state changed to %+v", s)
	}
}

func isButton(c remote.Control) bool {
	for _, b := range buttons {
		if b.control == c {
			return true
		}
	}
	return false
}

// ring is the cells just outside r: the row above and below and the column
// either side, corners included.
func ring(r remote.Rect) [][2]int {
	var cells [][2]int
	for x := r.X - 1; x <= r.X+r.W; x++ {
		cells = append(cells, [2]int{x, r.Y - 1}, [2]int{x, r.Y + r.H})
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		cells = append(cells, [2]int{r.X - 1, y}, [2]int{r.X + r.W, y})
	}
	return cells
}

func overlap(a, b remote.Rect) bool {
	if a.Empty() || b.Empty() {
		return false
	}
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}
