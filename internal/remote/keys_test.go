package remote_test

import (
	"testing"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/commands"
	"github.com/Kyu-seok/hush/internal/remote"
)

func TestVolumeKeysChangeTheVolumeByOneStep(t *testing.T) {
	raise := []string{"up", "k", "l", "=", "+", "right"}
	lower := []string{"down", "j", "h", "-", "left"}
	for _, key := range raise {
		r := openRemote(t, audio.Speakers(50, false), 40, 20)
		if r.sendKey(key) {
			t.Errorf("%q quit the Remote", key)
		}
		if got, want := r.fake.Current().Volume, 50+commands.Step; got != want {
			t.Errorf("%q: Volume = %d, want %d", key, got, want)
		}
	}
	for _, key := range lower {
		r := openRemote(t, audio.Speakers(50, false), 40, 20)
		if r.sendKey(key) {
			t.Errorf("%q quit the Remote", key)
		}
		if got, want := r.fake.Current().Volume, 50-commands.Step; got != want {
			t.Errorf("%q: Volume = %d, want %d", key, got, want)
		}
	}
}

func TestVolumeKeysClampAt0And100(t *testing.T) {
	r := openRemote(t, audio.Speakers(98, false), 40, 20)
	r.sendKey("up")
	if got := r.fake.Current().Volume; got != 100 {
		t.Errorf("up from 98: Volume = %d, want 100", got)
	}
	r.sendKey("up")
	if got := r.fake.Current().Volume; got != 100 {
		t.Errorf("up from 100: Volume = %d, want 100", got)
	}
	r.fake.Set(audio.Speakers(3, false))
	r.sendKey("down")
	if got := r.fake.Current().Volume; got != 0 {
		t.Errorf("down from 3: Volume = %d, want 0", got)
	}
	r.sendKey("down")
	if got := r.fake.Current().Volume; got != 0 {
		t.Errorf("down from 0: Volume = %d, want 0", got)
	}
}

func TestVolumeKeysLeaveMuteAlone(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, true), 40, 20)
	r.sendKey("up")
	r.sendKey("down")
	if !r.fake.Current().Muted {
		t.Error("changing the Volume turned Mute off")
	}
}

func TestMKeyTogglesMute(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	r.sendKey("m")
	if s := r.fake.Current(); !s.Muted || s.Volume != 50 {
		t.Fatalf("after m: %+v, want muted at Volume 50", s)
	}
	r.sendKey("m")
	if s := r.fake.Current(); s.Muted || s.Volume != 50 {
		t.Fatalf("after m twice: %+v, want not muted at Volume 50", s)
	}
}

func TestKeysUpdateTheViewAtOnce(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	r.sendKey("m")
	r.sendKey("up")
	if got := r.cells(remote.VolumeNumber); got[0] != "███ ███" || got[2] != "███ ███" || got[3] != "  █   █" {
		t.Errorf("after up from 50 the Volume number reads\n%v\nwant 55", got)
	}
	if !inverted(r.view().Content, "MUTED") {
		t.Error("after m the view should show MUTED inverted without waiting for a sync tick")
	}
}

func TestQAndCtrlCQuit(t *testing.T) {
	for _, key := range []string{"q", "ctrl+c"} {
		r := openRemote(t, audio.Speakers(50, false), 40, 20)
		if !r.sendKey(key) {
			t.Errorf("%q did not quit the Remote", key)
		}
		if s := r.fake.Current(); s != audio.Speakers(50, false) {
			t.Errorf("%q changed the state to %+v", key, s)
		}
	}
}

func TestOtherKeysDoNothing(t *testing.T) {
	for _, key := range []string{"enter", "esc", "space", "a", "x", "Q", "M", "0", "5"} {
		r := openRemote(t, audio.Speakers(50, false), 40, 20)
		before := r.screen()
		if r.sendKey(key) {
			t.Errorf("%q quit the Remote", key)
		}
		if s := r.fake.Current(); s != audio.Speakers(50, false) {
			t.Errorf("%q changed the state to %+v", key, s)
		}
		if r.screen() != before {
			t.Errorf("%q changed the view", key)
		}
	}
}

func TestVolumeKeysOnAFixedVolumeDeviceChangeNothing(t *testing.T) {
	r := openRemote(t, audio.FixedVolume("DELL U2720Q", true), 40, 20)
	for _, key := range []string{"up", "down"} {
		if r.sendKey(key) {
			t.Errorf("%q quit the Remote", key)
		}
	}
	if s := r.fake.Current(); s != audio.FixedVolume("DELL U2720Q", true) {
		t.Errorf("state changed to %+v", s)
	}
}

func TestMKeyWithoutMuteChangesNothing(t *testing.T) {
	state := audio.State{Volume: 40, Device: "Line Out", VolumeSettable: true}
	r := openRemote(t, state, 40, 20)
	if r.sendKey("m") {
		t.Error("m quit the Remote")
	}
	if s := r.fake.Current(); s != state {
		t.Errorf("state changed to %+v", s)
	}
}
