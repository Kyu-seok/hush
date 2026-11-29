package remote_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/remote"
)

// bar is the Volume bar's rectangle in the layout the view was rendered from.
func (r *remoteUnderTest) bar() remote.Rect {
	r.t.Helper()
	rect := r.layout().Rect(remote.VolumeBar)
	if rect.Empty() {
		r.t.Fatal("the Volume bar has no cells in the layout")
	}
	return rect
}

func TestPressOnTheBarsEndsSetsTheVolumeTo0And100(t *testing.T) {
	for _, size := range sizes {
		r := openRemote(t, audio.BuiltIn(50, false), size[0], size[1])
		bar := r.bar()
		for row := bar.Y; row < bar.Y+bar.H; row++ {
			r.sendPress(bar.X, row, tea.MouseLeft)
			if got := r.fake.Current().Volume; got != 0 {
				t.Errorf("%dx%d: press on the leftmost cell (row %d): Volume = %d, want 0", size[0], size[1], row, got)
			}
			r.sendRelease(bar.X, row, tea.MouseLeft)
			r.sendPress(bar.X+bar.W-1, row, tea.MouseLeft)
			if got := r.fake.Current().Volume; got != 100 {
				t.Errorf("%dx%d: press on the rightmost cell (row %d): Volume = %d, want 100", size[0], size[1], row, got)
			}
			r.sendRelease(bar.X+bar.W-1, row, tea.MouseLeft)
		}
	}
}

// Worked examples of the mapping from a column on the bar to a Volume: linear,
// leftmost cell 0, rightmost 100, rounded, and clamped past either end (which
// only a drag can reach).
func TestTheBarMapsColumnsLinearlyAndClampsPastTheEnds(t *testing.T) {
	for _, tt := range []struct {
		width, height int
		barWidth      int
		press         map[int]int // cell offset on the bar -> Volume
	}{
		// 40 columns, narrow: a 36-cell bar, 35 gaps, rounded.
		{40, 20, 36, map[int]int{0: 0, 1: 3, 17: 49, 18: 51, 34: 97, 35: 100}},
		// The narrowest wide layout: a 10-cell bar, 9 gaps.
		{56, 9, 10, map[int]int{0: 0, 1: 11, 4: 44, 5: 56, 8: 89, 9: 100}},
		// A very wide terminal: 101 cells, one per Volume.
		{200, 50, 101, map[int]int{0: 0, 1: 1, 50: 50, 99: 99, 100: 100}},
	} {
		r := openRemote(t, audio.BuiltIn(50, false), tt.width, tt.height)
		bar := r.bar()
		if bar.W != tt.barWidth {
			t.Fatalf("%dx%d: the Volume bar is %d cells wide; these examples are for %d", tt.width, tt.height, bar.W, tt.barWidth)
		}
		for offset, want := range tt.press {
			r.sendPress(bar.X+offset, bar.Y, tea.MouseLeft)
			r.sendRelease(bar.X+offset, bar.Y, tea.MouseLeft)
			if got := r.fake.Current().Volume; got != want {
				t.Errorf("%dx%d: press on bar cell %d: Volume = %d, want %d", tt.width, tt.height, offset, got, want)
			}
		}
		r.sendPress(bar.X+bar.W/2, bar.Y, tea.MouseLeft)
		for _, past := range []struct{ x, want int }{
			{bar.X - 1, 0}, {bar.X - 5, 0}, {-1, 0},
			{bar.X + bar.W, 100}, {bar.X + bar.W + 400, 100},
		} {
			r.sendMotion(past.x, bar.Y, tea.MouseLeft)
			if got := r.fake.Current().Volume; got != past.want {
				t.Errorf("%dx%d: drag to column %d, past the bar at %d-%d: Volume = %d, want %d", tt.width, tt.height, past.x, bar.X, bar.X+bar.W-1, got, past.want)
			}
		}
		r.sendRelease(bar.X, bar.Y, tea.MouseLeft)
	}
}

func TestPressOnTheBarJumpsToTheVolumeUnderTheFinger(t *testing.T) {
	for _, size := range sizes {
		r := openRemote(t, audio.BuiltIn(50, false), size[0], size[1])
		bar := r.bar()
		prev := -1
		for x := bar.X; x < bar.X+bar.W; x++ {
			r.sendPress(x, bar.Y+bar.H-1, tea.MouseLeft)
			got := r.fake.Current().Volume
			if got <= prev {
				t.Errorf("%dx%d: press at column %d: Volume = %d, not above column %d's %d", size[0], size[1], x, got, x-1, prev)
			}
			prev = got
			r.sendRelease(x, bar.Y, tea.MouseLeft)
		}
	}
}

func TestDraggingAlongTheBarMakesTheVolumeFollowThePointer(t *testing.T) {
	for _, size := range sizes {
		r := openRemote(t, audio.BuiltIn(50, false), size[0], size[1])
		bar := r.bar()
		mid := bar.X + bar.W/2
		r.sendPress(mid, bar.Y, tea.MouseLeft)
		atMid := r.fake.Current().Volume
		// The finger drifts off the bar's rows while dragging; only the column counts.
		steps := []struct{ x, y, want int }{
			{bar.X + bar.W - 1, bar.Y, 100},
			{bar.X, bar.Y + 1, 0},
			{mid, bar.Y - 3, atMid},
			{bar.X + bar.W + 4, bar.Y + 6, 100}, // past the right end
			{bar.X - 2, bar.Y, 0},               // past the left end
			{-1, bar.Y, 0},
		}
		for _, s := range steps {
			if r.sendMotion(s.x, s.y, tea.MouseLeft) {
				t.Errorf("%dx%d: motion to (%d,%d) quit the Remote", size[0], size[1], s.x, s.y)
			}
			if got := r.fake.Current().Volume; got != s.want {
				t.Errorf("%dx%d: drag to (%d,%d): Volume = %d, want %d", size[0], size[1], s.x, s.y, got, s.want)
			}
		}
	}
}

func TestReleaseEndsTheDrag(t *testing.T) {
	// SGR reports the button on release; the X10 fallback reports none.
	for _, button := range []tea.MouseButton{tea.MouseLeft, tea.MouseNone} {
		r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
		bar := r.bar()
		r.sendPress(bar.X, bar.Y, tea.MouseLeft)
		r.sendMotion(bar.X+2, bar.Y, tea.MouseLeft)
		r.sendRelease(bar.X+2, bar.Y, button)
		after := r.fake.Current().Volume
		r.sendMotion(bar.X+bar.W-1, bar.Y, tea.MouseLeft)
		r.sendMotion(bar.X+bar.W/2, bar.Y+1, tea.MouseLeft)
		if got := r.fake.Current().Volume; got != after {
			t.Errorf("release (%v), then motion: Volume = %d, want %d unchanged", button, got, after)
		}
	}
}

func TestADragThatStartsOutsideTheBarChangesNothing(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	bar := r.bar()
	starts := [][2]int{
		{bar.X + bar.W/2, bar.Y - 1},     // just above
		{bar.X + bar.W/2, bar.Y + bar.H}, // just below
		{bar.X - 1, bar.Y},               // just left
		{bar.X + bar.W, bar.Y},           // just right
	}
	x, y := r.centre(remote.VolumeNumber)
	starts = append(starts, [2]int{x, y})
	for _, start := range starts {
		r.sendPress(start[0], start[1], tea.MouseLeft)
		for col := bar.X; col < bar.X+bar.W; col += 3 {
			r.sendMotion(col, bar.Y, tea.MouseLeft)
		}
		r.sendRelease(bar.X, bar.Y, tea.MouseLeft)
		if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
			t.Errorf("drag from (%d,%d) across the bar changed the state to %+v", start[0], start[1], s)
		}
	}
}

func TestADragThatStartsOnAButtonDoesNotSteerTheVolume(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	bar := r.bar()
	r.tap(remote.PlusButton) // leaves the Remote with a finished tap
	x, y := r.centre(remote.MinusButton)
	r.sendPress(x, y, tea.MouseLeft)
	after := r.fake.Current().Volume
	r.sendMotion(bar.X, bar.Y, tea.MouseLeft)
	r.sendMotion(bar.X+bar.W-1, bar.Y, tea.MouseLeft)
	if got := r.fake.Current().Volume; got != after {
		t.Errorf("drag from [ - ] across the bar: Volume = %d, want %d", got, after)
	}
}

func TestARightButtonDragOnTheBarChangesNothing(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	bar := r.bar()
	r.sendPress(bar.X, bar.Y, tea.MouseRight)
	r.sendMotion(bar.X+bar.W-1, bar.Y, tea.MouseRight)
	if s := r.fake.Current(); s != audio.BuiltIn(50, false) {
		t.Errorf("right-button drag on the bar changed the state to %+v", s)
	}
}

func TestDraggingOnAFixedVolumeDeviceChangesNothing(t *testing.T) {
	state := audio.FixedVolume("DELL U2720Q", true)
	r := openRemote(t, state, 40, 20)
	bar := r.bar()
	r.sendPress(bar.X+bar.W/2, bar.Y, tea.MouseLeft)
	r.sendMotion(bar.X, bar.Y, tea.MouseLeft)
	r.sendMotion(bar.X+bar.W-1, bar.Y, tea.MouseLeft)
	r.sendRelease(bar.X+bar.W-1, bar.Y, tea.MouseLeft)
	if s := r.fake.Current(); s != state {
		t.Errorf("state changed to %+v", s)
	}
	if screen := r.screen(); strings.Contains(screen, "hush:") {
		t.Errorf("a drag on a Fixed-volume device showed an error:\n%s", screen)
	}
}

func TestADragEndsWhenTheDeviceTurnsFixedVolumeMidDrag(t *testing.T) {
	r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
	bar := r.bar()
	r.sendPress(bar.X, bar.Y, tea.MouseLeft) // Volume 0
	r.fake.Set(audio.FixedVolume("DELL U2720Q", true))
	r.sendTick()
	r.sendMotion(bar.X+bar.W-1, bar.Y, tea.MouseLeft)
	if s := r.fake.Current(); s != audio.FixedVolume("DELL U2720Q", true) {
		t.Errorf("motion on a Fixed-volume device changed the state to %+v", s)
	}
	// Back to a settable device with the finger still down: the drag is over.
	r.fake.Set(audio.BuiltIn(20, false))
	r.sendTick()
	r.sendMotion(bar.X+bar.W-1, bar.Y, tea.MouseLeft)
	if got := r.fake.Current().Volume; got != 20 {
		t.Errorf("motion after the bar was disabled mid-drag: Volume = %d, want 20 unchanged", got)
	}
}

func TestARightOrMiddleClickMidDragDoesNotEndTheDrag(t *testing.T) {
	for _, button := range []tea.MouseButton{tea.MouseRight, tea.MouseMiddle} {
		r := openRemote(t, audio.BuiltIn(50, false), 40, 20)
		bar := r.bar()
		r.sendPress(bar.X, bar.Y, tea.MouseLeft) // Volume 0, dragging
		r.sendPress(bar.X+bar.W/2, bar.Y, button)
		r.sendRelease(bar.X+bar.W/2, bar.Y, button) // SGR says which button let go
		if got := r.fake.Current().Volume; got != 0 {
			t.Errorf("%v click mid-drag: Volume = %d, want 0 unchanged", button, got)
		}
		r.sendMotion(bar.X+bar.W-1, bar.Y, tea.MouseLeft)
		if got := r.fake.Current().Volume; got != 100 {
			t.Errorf("%v click mid-drag, then motion to the right end: Volume = %d, want 100 (the drag goes on)", button, got)
		}
	}
}

// After a tap on the bar, the fill ends under the finger: the tapped cell is
// the last one filled. The leftmost cell (Volume 0) leaves the bar empty and
// the rightmost (Volume 100) fills it all.
func TestTheFillEndsUnderTheFingerAfterATapOnTheBar(t *testing.T) {
	for _, size := range sizes {
		r := openRemote(t, audio.BuiltIn(50, false), size[0], size[1])
		bar := r.bar()
		for k := range bar.W {
			r.sendPress(bar.X+k, bar.Y, tea.MouseLeft)
			r.sendRelease(bar.X+k, bar.Y, tea.MouseLeft)
			want := strings.Repeat("█", k+1) + strings.Repeat("░", bar.W-k-1)
			if k == 0 {
				want = strings.Repeat("░", bar.W)
			}
			for _, row := range r.cells(remote.VolumeBar) {
				if row != want {
					t.Errorf("%dx%d: tap on bar cell %d (Volume %d): row reads\n%s\nwant\n%s", size[0], size[1], k, r.fake.Current().Volume, row, want)
					break
				}
			}
		}
	}
}
