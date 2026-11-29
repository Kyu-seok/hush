package remote_test

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/remote"
)

func TestPastedTextIsIgnored(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	before := r.screen()
	for _, text := range []string{"q", "m", "-", "+", "qm-+kjhl", "\x03", "hello\nq\n"} {
		if r.sendPaste(text) {
			t.Errorf("pasting %q quit the Remote", text)
		}
	}
	if s := r.fake.Current(); s != audio.Speakers(50, false) {
		t.Errorf("pasting changed the state to %+v", s)
	}
	if r.screen() != before {
		t.Error("pasting changed the view")
	}
}

func TestInitSchedulesTheSyncTick(t *testing.T) {
	m := remote.New(audio.NewFake(audio.Speakers(50, false)))
	if m.Init() == nil {
		t.Fatal("Init should schedule the first sync tick")
	}
}

func TestSyncTickShowsAVolumeChangedElsewhere(t *testing.T) {
	r := openRemote(t, audio.Speakers(35, false), 40, 20)
	r.fake.Set(audio.Speakers(100, false))
	if got := r.cells(remote.VolumeNumber); got[4] != "███ ███" {
		t.Fatalf("view changed before the sync tick: %v", got)
	}
	r.sendTick()
	if got := r.cells(remote.VolumeNumber); got[4] != "███ ███ ███" {
		t.Errorf("after the sync tick the Volume number reads\n%s\nwant 100", strings.Join(got, "\n"))
	}
	for _, row := range r.cells(remote.VolumeBar) {
		if strings.Contains(row, "░") {
			t.Errorf("after the sync tick to 100 the bar should be full: %q", row)
		}
	}
}

func TestSyncTickShowsMuteChangedElsewhere(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	r.fake.Set(audio.Speakers(50, true))
	r.sendTick()
	if !inverted(r.view().Content, "MUTED") {
		t.Error("after the sync tick the view should show MUTED inverted")
	}
	r.fake.Set(audio.Speakers(50, false))
	r.sendTick()
	if strings.Contains(r.screen(), "MUTED") {
		t.Error("after Mute was turned off elsewhere and a sync tick, the view still shows MUTED")
	}
}

func TestSyncTickShowsANewOutputDevice(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	r.fake.Set(audio.State{Volume: 20, Device: "AirPods Pro", VolumeSettable: true, MuteSupported: true})
	r.sendTick()
	if got := strings.TrimSpace(strings.Join(r.cells(remote.DeviceName), "")); got != "AirPods Pro" {
		t.Errorf("after the sync tick the device name reads %q, want %q", got, "AirPods Pro")
	}
}

func TestAudioFailureIsShownAndClearsOnRecovery(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	r.fake.Fail(errors.New("no default output device"))
	r.sendTick()
	if !strings.Contains(r.screen(), "no default output device") {
		t.Errorf("an audio failure should be shown:\n%s", r.screen())
	}
	if r.sendKey("up") {
		t.Error("a key during an audio failure quit the Remote")
	}
	r.fake.Fail(nil)
	r.sendTick()
	if strings.Contains(r.screen(), "no default output device") {
		t.Errorf("the failure should clear once the audio port works again:\n%s", r.screen())
	}
}

func TestResizeRedrawsAtTheNewSize(t *testing.T) {
	r := openRemote(t, audio.Speakers(50, false), 40, 20)
	r.resize(60, 20)
	if got := r.layout().Width; got != 60 {
		t.Errorf("layout width after resize = %d, want 60", got)
	}
	if got := len([]rune(r.cells(remote.VolumeBar)[0])); got <= 36 {
		t.Errorf("the Volume bar should widen with the terminal, got %d cells", got)
	}
	var _ tea.Msg = remote.SyncMsg{}
}
