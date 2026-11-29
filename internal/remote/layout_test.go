package remote_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/commands"
	"github.com/Kyu-seok/hush/internal/remote"
)

// narrowSizes and wideSizes are terminal sizes that get the narrow and the
// wide layout: phone portrait, the sizes the tickets check by hand, phone
// landscape, iPad, the Mac, and the smallest each layout accepts.
var (
	narrowSizes = [][2]int{{40, 20}, {24, 19}, {30, 19}, {45, 30}, {50, 20}, {55, 19}}
	wideSizes   = [][2]int{{100, 10}, {56, 9}, {80, 24}, {120, 30}, {200, 50}}
	// tooSmallSizes are below every layout's minimum.
	tooSmallSizes = [][2]int{{20, 10}, {23, 19}, {40, 18}, {30, 16}, {100, 8}, {55, 10}, {10, 3}, {1, 1}, {5, 1}}
)

func TestLayoutIsChosenFromTheTerminalSize(t *testing.T) {
	for _, tt := range []struct {
		sizes [][2]int
		want  remote.Variant
	}{
		{narrowSizes, remote.Narrow},
		{wideSizes, remote.Wide},
		{tooSmallSizes, remote.TooSmall},
	} {
		for _, size := range tt.sizes {
			for _, state := range []audio.State{audio.Speakers(0, false), audio.Speakers(100, true)} {
				if got := remote.Arrange(size[0], size[1], state).Variant(); got != tt.want {
					t.Errorf("%dx%d: %v layout, want %v", size[0], size[1], got, tt.want)
				}
			}
		}
	}
}

func TestLayoutSwitchesOnEveryWindowSizeMessage(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	for _, step := range []struct {
		w, h int
		want remote.Variant
	}{
		{100, 10, remote.Wide},
		{40, 20, remote.Narrow},
		{20, 10, remote.TooSmall},
		{80, 24, remote.Wide},
		{30, 19, remote.Narrow},
	} {
		r.resize(step.w, step.h)
		if got := r.layout().Variant(); got != step.want {
			t.Errorf("after resizing to %dx%d: %v layout, want %v", step.w, step.h, got, step.want)
		}
	}
}

// allSizes is every size above, in every layout.
func allSizes() [][2]int {
	return append(append(append([][2]int{}, narrowSizes...), wideSizes...), tooSmallSizes...)
}

func TestEveryControlIsOnScreenAndApartInNarrowAndWide(t *testing.T) {
	for _, size := range append(append([][2]int{}, narrowSizes...), wideSizes...) {
		for _, state := range []audio.State{audio.Speakers(100, true), audio.Speakers(5, false), audio.FixedVolume("DELL U2720Q", true)} {
			l := remote.Arrange(size[0], size[1], state)
			for _, c := range allControls {
				rect := l.Rect(c)
				if rect.Empty() {
					t.Errorf("%dx%d %v: %v has no cells", size[0], size[1], l.Variant(), c)
					continue
				}
				if rect.X < 0 || rect.Y < 0 || rect.X+rect.W > size[0] || rect.Y+rect.H > size[1] {
					t.Errorf("%dx%d %v: %v at %+v reaches past the screen", size[0], size[1], l.Variant(), c, rect)
				}
				for _, other := range allControls {
					if other != c && overlap(rect, l.Rect(other)) {
						t.Errorf("%dx%d %v: %v at %+v overlaps %v at %+v", size[0], size[1], l.Variant(), c, rect, other, l.Rect(other))
					}
				}
			}
			minBar := 3
			if l.Variant() == remote.Narrow {
				minBar = 2
			}
			if h := l.Rect(remote.VolumeBar).H; h < minBar {
				t.Errorf("%dx%d %v: Volume bar is %d rows tall, want at least %d", size[0], size[1], l.Variant(), h, minBar)
			}
			if w := l.Rect(remote.VolumeBar).W; w < 10 {
				t.Errorf("%dx%d %v: Volume bar is %d cells wide, want at least 10", size[0], size[1], l.Variant(), w)
			}
		}
	}
}

func TestNarrowLayoutStacksTheControls(t *testing.T) {
	for _, size := range narrowSizes {
		l := remote.Arrange(size[0], size[1], audio.Speakers(100, false))
		top := l.Rect(remote.QuitButton)
		number, bar := l.Rect(remote.VolumeNumber), l.Rect(remote.VolumeBar)
		minus, plus, mute := l.Rect(remote.MinusButton), l.Rect(remote.PlusButton), l.Rect(remote.MuteButton)
		if top.Y != 0 || l.Rect(remote.DeviceName).Y != 0 {
			t.Errorf("%dx%d: device name and ✕ should be on the top row", size[0], size[1])
		}
		if !(number.Y+number.H <= bar.Y && bar.Y+bar.H <= minus.Y) {
			t.Errorf("%dx%d: want the number above the bar above the buttons: %+v %+v %+v", size[0], size[1], number, bar, minus)
		}
		if minus.Y != plus.Y || minus.X+minus.W > plus.X {
			t.Errorf("%dx%d: want - and + side by side, - on the left: %+v %+v", size[0], size[1], minus, plus)
		}
		if mute.Y < minus.Y+minus.H || mute.X > minus.X || mute.X+mute.W < plus.X+plus.W {
			t.Errorf("%dx%d: want MUTE below - and +, spanning both: %+v %+v %+v", size[0], size[1], minus, plus, mute)
		}
	}
}

func TestWideLayoutPutsTheControlsInOneRow(t *testing.T) {
	for _, size := range wideSizes {
		l := remote.Arrange(size[0], size[1], audio.Speakers(100, false))
		row := []remote.Control{remote.MinusButton, remote.VolumeNumber, remote.VolumeBar, remote.PlusButton, remote.MuteButton}
		top := l.Rect(remote.QuitButton)
		for i, c := range row {
			rect := l.Rect(c)
			if rect.Y < top.Y+top.H {
				t.Errorf("%dx%d: %v at %+v should be under the device name and ✕", size[0], size[1], c, rect)
			}
			if i > 0 {
				prev := l.Rect(row[i-1])
				if prev.X+prev.W > rect.X {
					t.Errorf("%dx%d: %v at %+v should be right of %v at %+v", size[0], size[1], c, rect, row[i-1], prev)
				}
				if rect.Y >= prev.Y+prev.H || prev.Y >= rect.Y+rect.H {
					t.Errorf("%dx%d: %v at %+v and %v at %+v should share rows", size[0], size[1], c, rect, row[i-1], prev)
				}
			}
		}
	}
}

// The wide Volume bar keeps its place whatever the Volume, so a drag maps
// columns to the same Volumes all the way through.
func TestWideVolumeBarDoesNotMoveWithTheVolume(t *testing.T) {
	want := remote.Arrange(100, 10, audio.Speakers(100, false)).Rect(remote.VolumeBar)
	for _, v := range []int{0, 5, 50} {
		if got := remote.Arrange(100, 10, audio.Speakers(v, false)).Rect(remote.VolumeBar); got != want {
			t.Errorf("Volume %d: bar at %+v, at Volume 100 it is at %+v", v, got, want)
		}
	}
}

func TestNoLineExceedsTheTerminalAtAnySize(t *testing.T) {
	korean := audio.Speakers(100, true)
	korean.Device = "MacBook Air 스피커 스피커 스피커 스피커 스피커 스피커 스피커"
	odd := audio.Speakers(7, false)
	odd.Device = "A스피커" // a double-width character can't be cut in half
	for _, size := range allSizes() {
		for _, state := range []audio.State{audio.Speakers(100, true), korean, odd, audio.FixedVolume("DELL U2720Q", false)} {
			r := openRemote(t, state, size[0], size[1])
			lines := r.screenLines()
			if len(lines) > size[1] {
				t.Errorf("%dx%d: %d rows rendered", size[0], size[1], len(lines))
			}
			for i, line := range lines {
				if n := lipgloss.Width(line); n > size[0] {
					t.Errorf("%dx%d %q: row %d is %d cells wide: %q", size[0], size[1], state.Device, i, n, line)
				}
			}
		}
	}
}

func TestTooSmallViewShowsTheVolumeAndAHint(t *testing.T) {
	for _, size := range [][2]int{{20, 10}, {40, 18}, {100, 8}, {15, 2}} {
		r := openRemote(t, audio.Speakers(35, true), size[0], size[1])
		screen := r.screen()
		if !strings.Contains(screen, "35") {
			t.Errorf("%dx%d: the too-small view should show the Volume:\n%s", size[0], size[1], screen)
		}
		if !strings.Contains(screen, "pane too small") {
			t.Errorf("%dx%d: the too-small view should say the pane is too small:\n%s", size[0], size[1], screen)
		}
		var rest []string
		for _, line := range r.screenLines() {
			line = strings.TrimSpace(strings.NewReplacer("Volume 35", "", "pane too small", "").Replace(line))
			if line != "" {
				rest = append(rest, line)
			}
		}
		if len(rest) > 0 {
			t.Errorf("%dx%d: the too-small view should show only the Volume and the hint, also got %q", size[0], size[1], rest)
		}
		for _, c := range []remote.Control{remote.MinusButton, remote.PlusButton, remote.MuteButton, remote.QuitButton, remote.VolumeBar} {
			if !r.layout().Rect(c).Empty() {
				t.Errorf("%dx%d: the too-small view should not place %v", size[0], size[1], c)
			}
		}
	}
	tiny := openRemote(t, audio.Speakers(35, false), 9, 1)
	if !strings.Contains(tiny.screen(), "35") {
		t.Errorf("9x1: the Volume should still show: %q", tiny.screen())
	}
}

func TestTooSmallViewShowsAFixedVolumeDevice(t *testing.T) {
	r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 30, 10)
	if !strings.Contains(r.screen(), "volume fixed by device") {
		t.Errorf("the too-small view should say the Volume is fixed:\n%s", r.screen())
	}
}

func TestKeysWorkInTheTooSmallView(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 20, 10)
	r.sendKey("up")
	r.sendKey("m")
	if s := r.fake.Current(); s.Volume != 50+commands.Step || !s.Muted {
		t.Errorf("after up and m: %+v, want Volume %d muted", s, 50+commands.Step)
	}
	if !strings.Contains(r.screen(), "55") {
		t.Errorf("the too-small view should show the new Volume:\n%s", r.screen())
	}
	if !r.sendKey("q") {
		t.Error("q should quit from the too-small view")
	}
}

func TestPressesInTheTooSmallViewChangeNothing(t *testing.T) {
	for _, size := range [][2]int{{20, 10}, {40, 18}} {
		for y := range size[1] {
			for x := range size[0] {
				r := openRemote(t, audio.Speakers(50, false), size[0], size[1])
				if r.sendPress(x, y, tea.MouseLeft) {
					t.Errorf("%dx%d: press at (%d, %d) quit the Remote", size[0], size[1], x, y)
				}
				if s := r.fake.Current(); s != audio.Speakers(50, false) {
					t.Errorf("%dx%d: press at (%d, %d) changed the state to %+v", size[0], size[1], x, y, s)
				}
			}
		}
	}
}

func TestFixedVolumeNoticeShowsInNarrowAndWide(t *testing.T) {
	for _, size := range append(append([][2]int{}, narrowSizes...), wideSizes...) {
		r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), size[0], size[1])
		got := strings.Join(strings.Fields(strings.Join(r.cells(remote.VolumeNumber), " ")), " ")
		if got != "volume fixed by device" {
			t.Errorf("%dx%d %v: the Volume number's cells read %q, want \"volume fixed by device\"", size[0], size[1], r.layout().Variant(), got)
		}
	}
}

// After a resize, taps land on the controls of the new layout.
func TestTapsFollowTheLayoutAfterAResize(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	for _, size := range [][2]int{{100, 10}, {30, 19}, {80, 24}, {20, 10}, {45, 30}} {
		r.resize(size[0], size[1])
		if r.layout().Variant() == remote.TooSmall {
			continue
		}
		before := r.fake.Current().Volume
		r.tap(remote.PlusButton)
		if got := r.fake.Current().Volume; got != before+commands.Step {
			t.Errorf("%dx%d: tap on + took the Volume from %d to %d", size[0], size[1], before, got)
		}
		r.tap(remote.MinusButton)
		r.tap(remote.MuteButton)
		r.tap(remote.MuteButton)
		if s := r.fake.Current(); s.Volume != before || s.Muted {
			t.Errorf("%dx%d: after +, -, MUTE, MUTE: %+v, want Volume %d not muted", size[0], size[1], s, before)
		}
	}
}
