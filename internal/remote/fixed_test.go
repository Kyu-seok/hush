package remote_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/remote"
)

func TestFixedVolumeDeviceShowsVolumeFixedByDeviceInPlaceOfTheNumber(t *testing.T) {
	r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	got := strings.TrimSpace(strings.Join(r.cells(remote.VolumeNumber), " "))
	if got != "volume fixed by device" {
		t.Errorf("Volume number cells read %q, want %q", got, "volume fixed by device")
	}
	if strings.Contains(r.screen(), "███") {
		t.Errorf("a Fixed-volume device should not show a large Volume number:\n%s", r.screen())
	}
}

func TestFixedVolumeDeviceGreysOutTheVolumeBar(t *testing.T) {
	fixed := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	if !greyed(fixed.view().Content, "░░░░") {
		t.Errorf("on a Fixed-volume device the Volume bar should be greyed out (faint):\n%q", fixed.view().Content)
	}
	if fixed.layout().Enabled(remote.VolumeBar) {
		t.Error("on a Fixed-volume device the layout should mark the Volume bar disabled")
	}

	normal := openRemote(t, audio.Speakers(50, false), 40, 20)
	if greyed(normal.view().Content, "░") || greyed(normal.view().Content, "█") {
		t.Error("on a normal Output device the Volume bar should not be greyed out")
	}
	if !normal.layout().Enabled(remote.VolumeBar) {
		t.Error("on a normal Output device the layout should mark the Volume bar enabled")
	}
}

// greyed reports whether label appears in raw (the view with ANSI codes) in
// bright black (SGR 90): how the Remote greys out a control. (The key hint is
// faint but keeps the default colour, so it doesn't count.)
func greyed(raw, label string) bool {
	return underSGR(raw, label, "90", "39")
}

func TestMuteWorksOnAFixedVolumeDeviceWithMute(t *testing.T) {
	r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	if greyed(r.view().Content, "MUTE") || !r.layout().Enabled(remote.MuteButton) {
		t.Error("MUTE should not be greyed out on a device that supports Mute")
	}
	r.sendKey("m")
	if !r.fake.Current().Muted {
		t.Fatal("m should turn Mute on for a Fixed-volume device with Mute")
	}
	if !inverted(r.view().Content, "MUTED") {
		t.Error("after m the view should show MUTED inverted")
	}
}

func TestMuteIsGreyedOutAndInertWithoutMute(t *testing.T) {
	for _, state := range []audio.State{
		audio.FixedVolume("LG HDR 4K", false),
		{Volume: 40, Device: "Line Out", VolumeSettable: true},
	} {
		r := openRemote(t, state, 40, 20)
		if !greyed(r.view().Content, "MUTE") {
			t.Errorf("%s: MUTE should be greyed out without Mute:\n%q", state.Device, r.view().Content)
		}
		if !greyed(r.view().Content, "╭─") {
			t.Errorf("%s: MUTE's border should be grey without Mute", state.Device)
		}
		if r.layout().Enabled(remote.MuteButton) {
			t.Errorf("%s: the layout should mark MUTE disabled without Mute", state.Device)
		}
		before := r.screen()
		if r.sendKey("m") {
			t.Errorf("%s: m quit the Remote", state.Device)
		}
		if s := r.fake.Current(); s != state {
			t.Errorf("%s: m changed the state to %+v", state.Device, s)
		}
		if r.screen() != before {
			t.Errorf("%s: m changed the view", state.Device)
		}
	}
}

func TestVolumeKeysOnAFixedVolumeDeviceLeaveTheViewAlone(t *testing.T) {
	r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	before := r.screen()
	for _, key := range []string{"up", "k", "l", "=", "+", "right", "down", "j", "h", "-", "left"} {
		if r.sendKey(key) {
			t.Errorf("%q quit the Remote", key)
		}
	}
	if r.screen() != before {
		t.Errorf("Volume keys on a Fixed-volume device changed the view:\n%s", r.screen())
	}
}

func TestSyncTickFollowsTheOutputDeviceFromNormalToFixedAndBack(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	deviceName := func() string { return strings.TrimSpace(strings.Join(r.cells(remote.DeviceName), "")) }

	r.fake.Set(audio.FixedVolume("LG HDR 4K", false))
	if deviceName() != "MacBook Air Speakers" {
		t.Fatal("the view changed before the sync tick")
	}
	r.sendTick()
	if got := deviceName(); got != "LG HDR 4K" {
		t.Errorf("after the swap to a Fixed-volume device the device name reads %q", got)
	}
	if !strings.Contains(r.screen(), "volume fixed by device") {
		t.Errorf("after the swap to a Fixed-volume device the view should say so:\n%s", r.screen())
	}
	if !greyed(r.view().Content, "░░░░") || !greyed(r.view().Content, "MUTE") {
		t.Error("after the swap the Volume bar and MUTE should be greyed out")
	}
	r.sendKey("up")
	r.sendKey("m")
	if s := r.fake.Current(); s != audio.FixedVolume("LG HDR 4K", false) {
		t.Errorf("keys on the Fixed-volume device changed the state to %+v", s)
	}

	r.fake.Set(audio.State{Volume: 20, Device: "AirPods Pro", VolumeSettable: true, MuteSupported: true})
	r.sendTick()
	if got := deviceName(); got != "AirPods Pro" {
		t.Errorf("after the swap back the device name reads %q", got)
	}
	if strings.Contains(r.screen(), "volume fixed by device") {
		t.Errorf("after the swap back the view still says the Volume is fixed:\n%s", r.screen())
	}
	if got := r.cells(remote.VolumeNumber); got[0] != "███ ███" || got[1] != "  █ █ █" {
		t.Errorf("after the swap back the Volume number reads\n%s\nwant 20", strings.Join(got, "\n"))
	}
	if greyed(r.view().Content, "░") || greyed(r.view().Content, "MUTE") {
		t.Error("after the swap back nothing should be greyed out")
	}
	r.sendKey("up")
	r.sendKey("m")
	if s := r.fake.Current(); s.Volume != 25 || !s.Muted {
		t.Errorf("after the swap back up and m should work, state is %+v", s)
	}
}

func TestFixedVolumeViewFitsNarrowTerminals(t *testing.T) {
	for _, size := range [][2]int{{40, 20}, {30, 16}, {20, 10}} {
		r := openRemote(t, audio.FixedVolume("DELL U2720Q", false), size[0], size[1])
		for i, line := range r.screenLines() {
			if n := ansi.StringWidth(line); n > size[0] {
				t.Errorf("%dx%d: row %d is %d cells wide: %q", size[0], size[1], i, n, line)
			}
		}
		if !strings.Contains(r.screen(), "volume fixed") {
			t.Errorf("%dx%d: the start of \"volume fixed by device\" should show:\n%s", size[0], size[1], r.screen())
		}
	}
}

// underSGR reports whether label appears in raw (the view with ANSI codes)
// while the SGR attribute on is set, until a reset or the attribute off.
func underSGR(raw, label, on, off string) bool {
	re := regexp.MustCompile(`\x1b\[([0-9;:]*)m([^\x1b]*)`)
	set := false
	for _, m := range re.FindAllStringSubmatch(raw, -1) {
		params := strings.FieldsFunc(m[1], func(r rune) bool { return r == ';' || r == ':' })
		if len(params) == 0 {
			set = false
		}
		for _, p := range params {
			switch p {
			case "0", off:
				set = false
			case on:
				set = true
			}
		}
		if set && strings.Contains(m[2], label) {
			return true
		}
	}
	return false
}

func TestStepButtonsAreGreyedOutOnAFixedVolumeDevice(t *testing.T) {
	fixed := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	normal := openRemote(t, audio.Speakers(50, false), 40, 20)
	for _, c := range []remote.Control{remote.MinusButton, remote.PlusButton} {
		if fixed.layout().Enabled(c) {
			t.Errorf("on a Fixed-volume device the layout should mark %v disabled", c)
		}
		if !normal.layout().Enabled(c) {
			t.Errorf("on a normal Output device the layout should mark %v enabled", c)
		}
		label := strings.TrimSpace(strings.Trim(fixed.cells(c)[1], "│"))
		if !greyed(fixed.view().Content, label) {
			t.Errorf("on a Fixed-volume device %v (%q) should be greyed out", c, label)
		}
		if greyed(normal.view().Content, label) {
			t.Errorf("on a normal Output device %v (%q) should not be greyed out", c, label)
		}
	}
	if !fixed.layout().Enabled(remote.QuitButton) || greyed(fixed.view().Content, "✕") {
		t.Error("✕ should stay enabled on a Fixed-volume device")
	}
}

func TestTapsOnGreyedOutControlsChangeNothing(t *testing.T) {
	for _, state := range []audio.State{
		audio.FixedVolume("LG HDR 4K", false),
		audio.FixedVolume("DELL U2720Q", true),
	} {
		r := openRemote(t, state, 40, 20)
		before := r.screen()
		for _, c := range []remote.Control{remote.MinusButton, remote.PlusButton, remote.VolumeBar, remote.VolumeNumber} {
			if r.tap(c) {
				t.Errorf("%s: tapping %v quit the Remote", state.Device, c)
			}
		}
		if !state.MuteSupported && r.tap(remote.MuteButton) {
			t.Errorf("%s: tapping MUTE quit the Remote", state.Device)
		}
		if s := r.fake.Current(); s != state {
			t.Errorf("%s: taps changed the state to %+v", state.Device, s)
		}
		if r.screen() != before {
			t.Errorf("%s: taps on greyed-out controls changed the view:\n%s", state.Device, r.screen())
		}
	}
}

func TestTapOnMuteWorksOnAFixedVolumeDeviceWithMute(t *testing.T) {
	r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	r.tap(remote.MuteButton)
	if !r.fake.Current().Muted {
		t.Fatal("tapping MUTE should turn Mute on for a Fixed-volume device with Mute")
	}
	if !inverted(r.view().Content, "MUTED") {
		t.Error("after the tap the view should show MUTED inverted")
	}
}

func TestTapsFollowTheOutputDeviceAfterASyncTick(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	r.fake.Set(audio.FixedVolume("LG HDR 4K", false))
	r.sendTick()
	r.tap(remote.PlusButton)
	r.tap(remote.MuteButton)
	if s := r.fake.Current(); s != audio.FixedVolume("LG HDR 4K", false) {
		t.Errorf("taps on the Fixed-volume device changed the state to %+v", s)
	}
	r.fake.Set(audio.Speakers(50, false))
	r.sendTick()
	r.tap(remote.PlusButton)
	r.tap(remote.MuteButton)
	if s := r.fake.Current(); s.Volume != 55 || !s.Muted {
		t.Errorf("after the swap back + and MUTE taps should work, state is %+v", s)
	}
}
