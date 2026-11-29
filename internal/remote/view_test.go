package remote_test

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/remote"
)

func TestViewIsFullScreenWithBracketedPaste(t *testing.T) {
	r := openRemote(t, audio.Speakers(30, false), 40, 20)
	v := r.view()
	if !v.AltScreen {
		t.Error("the Remote should use the alternate screen")
	}
	if v.DisableBracketedPasteMode {
		t.Error("bracketed paste should stay on, so pasted text arrives as a paste and not as keys")
	}
}

func TestViewShowsTheOutputDeviceName(t *testing.T) {
	r := openRemote(t, audio.Speakers(30, false), 40, 20)
	got := strings.TrimSpace(strings.Join(r.cells(remote.DeviceName), ""))
	if got != "MacBook Air Speakers" {
		t.Fatalf("device name cells = %q, want %q", got, "MacBook Air Speakers")
	}
}

func TestViewTruncatesALongOutputDeviceName(t *testing.T) {
	state := audio.Speakers(30, false)
	state.Device = "A Very Long Output Device Name That Does Not Fit"
	r := openRemote(t, state, 30, 20)
	for i, line := range r.screenLines() {
		if n := ansi.StringWidth(line); n > 30 {
			t.Errorf("line %d is %d cells wide, terminal is 30: %q", i, n, line)
		}
	}
	if !strings.Contains(r.screen(), "A Very Long") {
		t.Errorf("the start of the device name should still show:\n%s", r.screen())
	}
}

// The Volume is drawn as large digits, five rows tall.
// macOS names the built-in speakers in the system language, e.g. Korean,
// whose characters are two cells wide.
func TestViewFitsAWideCharacterDeviceName(t *testing.T) {
	state := audio.Speakers(30, false)
	state.Device = "MacBook Air 스피커 스피커 스피커 스피커"
	r := openRemote(t, state, 30, 20)
	for i, line := range r.screenLines() {
		if n := ansi.StringWidth(line); n > 30 {
			t.Errorf("line %d is %d cells wide, terminal is 30: %q", i, n, line)
		}
	}
	if !strings.Contains(r.screen(), "MacBook Air 스피커") {
		t.Errorf("the start of the device name should show:\n%s", r.screen())
	}
}

func TestViewShowsTheVolumeAsALargeNumber(t *testing.T) {
	tests := []struct {
		volume int
		want   []string
	}{
		{35, []string{
			"███ ███",
			"  █ █  ",
			"███ ███",
			"  █   █",
			"███ ███",
		}},
		{100, []string{
			" █  ███ ███",
			"██  █ █ █ █",
			" █  █ █ █ █",
			" █  █ █ █ █",
			"███ ███ ███",
		}},
		{0, []string{
			"███",
			"█ █",
			"█ █",
			"█ █",
			"███",
		}},
	}
	for _, tt := range tests {
		r := openRemote(t, audio.Speakers(tt.volume, false), 40, 20)
		got := r.cells(remote.VolumeNumber)
		if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
			t.Errorf("Volume %d drawn as\n%s\nwant\n%s", tt.volume, strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
		}
	}
}

func TestVolumeBarFillsInProportion(t *testing.T) {
	tests := []struct {
		volume   int
		wantFill func(width int) (lo, hi int)
	}{
		{0, func(int) (int, int) { return 0, 0 }},
		{100, func(w int) (int, int) { return w, w }},
		{50, func(w int) (int, int) { return w/2 - 1, w/2 + 1 }},
	}
	for _, tt := range tests {
		r := openRemote(t, audio.Speakers(tt.volume, false), 40, 20)
		rows := r.cells(remote.VolumeBar)
		if len(rows) < 2 {
			t.Errorf("Volume bar is %d rows tall, want at least 2", len(rows))
		}
		for _, row := range rows {
			width := len([]rune(row))
			filled := strings.Count(row, "█")
			if lo, hi := tt.wantFill(width); filled < lo || filled > hi {
				t.Errorf("Volume %d: bar row %q has %d of %d cells filled, want %d to %d", tt.volume, row, filled, width, lo, hi)
			}
			if empty := strings.Count(row, "░"); filled+empty != width {
				t.Errorf("Volume %d: bar row %q is not all filled or empty cells", tt.volume, row)
			}
		}
	}
}

func TestMuteShowsMuteWhenOffAndInvertedMutedWhenOn(t *testing.T) {
	off := openRemote(t, audio.Speakers(30, false), 40, 20)
	label := strings.Join(off.cells(remote.MuteButton), "\n")
	if !strings.Contains(label, "MUTE") || strings.Contains(label, "MUTED") {
		t.Errorf("with Mute off the MUTE control reads\n%s\nwant MUTE", label)
	}
	if inverted(off.view().Content, "MUTE") {
		t.Error("with Mute off MUTE should not be inverted")
	}

	on := openRemote(t, audio.Speakers(30, true), 40, 20)
	label = strings.Join(on.cells(remote.MuteButton), "\n")
	if !strings.Contains(label, "MUTED") {
		t.Errorf("with Mute on the MUTE control reads\n%s\nwant MUTED", label)
	}
	if !inverted(on.view().Content, "MUTED") {
		t.Errorf("with Mute on MUTED should be drawn inverted (SGR 7):\n%q", on.view().Content)
	}
}

func TestMuteControlIsABorderedBox(t *testing.T) {
	r := openRemote(t, audio.Speakers(30, false), 40, 20)
	rows := r.cells(remote.MuteButton)
	if len(rows) < 3 {
		t.Fatalf("MUTE is %d rows tall, want at least 3", len(rows))
	}
	for _, row := range []string{rows[0], rows[len(rows)-1]} {
		if strings.TrimSpace(row) == "" || strings.ContainsAny(row, "MUTED") {
			t.Errorf("MUTE should have a border above and below its label, got rows %q", rows)
		}
	}
}

// inverted reports whether label appears in raw (the view with ANSI codes)
// while reverse video (SGR 7) is on.
func inverted(raw, label string) bool {
	re := regexp.MustCompile(`\x1b\[([0-9;:]*)m([^\x1b]*)`)
	reverse := false
	for _, m := range re.FindAllStringSubmatch(raw, -1) {
		params := strings.FieldsFunc(m[1], func(r rune) bool { return r == ';' || r == ':' })
		if len(params) == 0 {
			reverse = false
		}
		for _, p := range params {
			switch p {
			case "0":
				reverse = false
			case "7":
				reverse = true
			case "27":
				reverse = false
			}
		}
		if reverse && strings.Contains(m[2], label) {
			return true
		}
	}
	return false
}

func TestViewIsEmptyBeforeTheWindowSizeIsKnown(t *testing.T) {
	m := remote.New(audio.NewFake(audio.Speakers(30, false)))
	if got := m.View().Content; got != "" {
		t.Fatalf("view before any window size = %q, want empty", got)
	}
	var _ tea.Model = m
}

func TestNoLineExceedsTheTerminalWidthOrHeight(t *testing.T) {
	for _, size := range [][2]int{{40, 20}, {30, 16}, {80, 24}, {20, 10}} {
		r := openRemote(t, audio.Speakers(100, true), size[0], size[1])
		lines := r.screenLines()
		if len(lines) > size[1] {
			t.Errorf("%dx%d: %d rows rendered", size[0], size[1], len(lines))
		}
		for i, line := range lines {
			if n := ansi.StringWidth(line); n > size[0] {
				t.Errorf("%dx%d: row %d is %d cells wide: %q", size[0], size[1], i, n, line)
			}
		}
	}
}
