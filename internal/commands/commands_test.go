package commands_test

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/commands"
)

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, port audio.Port, args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := commands.Run(args, &out, &errOut, port)
	return result{code, out.String(), errOut.String()}
}

func TestGetPrintsBareVolume(t *testing.T) {
	r := run(t, audio.NewFake(audio.Speakers(30, false)), "get")
	if r.code != 0 || r.stdout != "30\n" || r.stderr != "" {
		t.Fatalf("got %+v, want code 0, stdout \"30\\n\", no stderr", r)
	}
}

func TestStatus(t *testing.T) {
	tests := []struct {
		name  string
		state audio.State
		want  string
	}{
		{"not muted", audio.Speakers(30, false), "30% · not muted · MacBook Air Speakers\n"},
		{"muted", audio.Speakers(75, true), "75% · muted · MacBook Air Speakers\n"},
		{"fixed volume", audio.FixedVolume("DELL U2720Q", true), "volume fixed by device · not muted · DELL U2720Q\n"},
		{"fixed volume, no mute", audio.FixedVolume("USB DAC", false), "volume fixed by device · mute not supported · USB DAC\n"},
		{"no mute", audio.State{Volume: 50, Device: "Line Out", VolumeSettable: true}, "50% · mute not supported · Line Out\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, audio.NewFake(tt.state), "status")
			if r.code != 0 || r.stdout != tt.want || r.stderr != "" {
				t.Fatalf("got %+v, want code 0, stdout %q, no stderr", r, tt.want)
			}
		})
	}
}

func TestAudioFailureExits1(t *testing.T) {
	for _, cmd := range []string{"get", "status", "mute", "unmute", "toggle"} {
		t.Run(cmd, func(t *testing.T) {
			fake := audio.NewFake(audio.Speakers(30, false))
			fake.Fail(errors.New("no default output device"))
			r := run(t, fake, cmd)
			if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "no default output device") {
				t.Fatalf("got %+v, want code 1, no stdout, the error on stderr", r)
			}
		})
	}
}

func TestGetOnFixedVolumeDeviceFails(t *testing.T) {
	r := run(t, audio.NewFake(audio.FixedVolume("DELL U2720Q", true)), "get")
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "volume fixed by device") {
		t.Fatalf("got %+v, want code 1, no stdout, \"volume fixed by device\" on stderr", r)
	}
}

func TestHelpSpellingsPrintTheSameUsage(t *testing.T) {
	port := audio.NewFake(audio.Speakers(30, false))
	want := run(t, port, "help")
	if want.code != 0 || want.stderr != "" || !strings.Contains(want.stdout, "Usage:") {
		t.Fatalf("help: got %+v, want code 0, usage on stdout, no stderr", want)
	}
	for _, spelling := range []string{"-h", "--help"} {
		if got := run(t, port, spelling); got != want {
			t.Errorf("%s: got %+v, want the same as help", spelling, got)
		}
	}
}

func TestHelpSaysNoArgumentsOpensTheRemote(t *testing.T) {
	r := run(t, audio.NewFake(audio.Speakers(30, false)), "help")
	_, usageSection, _ := strings.Cut(r.stdout, "Usage:\n")
	usageSection, _, _ = strings.Cut(usageSection, "\n\n")
	found := false
	for _, line := range strings.Split(usageSection, "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "hush" && strings.Contains(line, "Remote") {
			found = true
		}
	}
	if !found {
		t.Errorf("the usage should say that hush with no arguments opens the Remote:\n%s", r.stdout)
	}
}

// listedCommands returns the Command names in the usage's "Commands:" section.
func listedCommands(usage string) []string {
	var names []string
	_, section, _ := strings.Cut(usage, "Commands:\n")
	for _, line := range strings.Split(section, "\n") {
		if !strings.HasPrefix(line, "  ") {
			break
		}
		names = append(names, strings.Fields(line)[0])
	}
	return names
}

func TestHelpListsExactlyTheCommandsThatExist(t *testing.T) {
	port := audio.NewFake(audio.Speakers(30, false))
	listed := listedCommands(run(t, port, "help").stdout)
	want := []string{"get", "status", "set", "up", "down", "mute", "unmute", "toggle", "help", "version"}
	if !slices.Equal(listed, want) {
		t.Fatalf("help lists %q, want %q", listed, want)
	}
	// Arguments that make a listed Command succeed; the rest need none.
	exampleArgs := map[string][]string{"set": {"40"}}
	for _, name := range listed {
		if r := run(t, port, append([]string{name}, exampleArgs[name]...)...); r.code != 0 {
			t.Errorf("listed Command %q exits %d: %+v", name, r.code, r)
		}
	}
}

func TestVersionDefaultsToDev(t *testing.T) {
	r := run(t, audio.NewFake(audio.Speakers(30, false)), "version")
	if r.code != 0 || r.stdout != "hush dev\n" || r.stderr != "" {
		t.Fatalf("got %+v, want code 0, stdout \"hush dev\\n\", no stderr", r)
	}
}

func TestUsageErrorsExit2(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no Command", nil, "Usage:"},
		{"unknown Command", []string{"louder"}, `unknown command "louder"`},
		{"unknown flag", []string{"--loud"}, `unknown command "--loud"`},
		{"get with an argument", []string{"get", "5"}, "get takes no arguments"},
		{"status with an argument", []string{"status", "x"}, "status takes no arguments"},
		{"version with an argument", []string{"version", "x"}, "version takes no arguments"},
		{"help with an argument", []string{"help", "x"}, "help takes no arguments"},
		{"mute with an argument", []string{"mute", "x"}, "mute takes no arguments"},
		{"unmute with an argument", []string{"unmute", "x"}, "unmute takes no arguments"},
		{"toggle with an argument", []string{"toggle", "x"}, "toggle takes no arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := audio.NewFake(audio.Speakers(30, false))
			r := run(t, fake, tt.args...)
			if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, tt.want) {
				t.Fatalf("got %+v, want code 2, no stdout, %q on stderr", r, tt.want)
			}
			if fake.Current() != audio.Speakers(30, false) {
				t.Errorf("state changed to %+v", fake.Current())
			}
		})
	}
}

func TestMuteAndUnmuteSetMuteAndLeaveTheVolume(t *testing.T) {
	tests := []struct {
		cmd       string
		start     bool
		wantMuted bool
	}{
		{"mute", false, true},
		{"mute", true, true},
		{"unmute", true, false},
		{"unmute", false, false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s when muted=%v", tt.cmd, tt.start), func(t *testing.T) {
			fake := audio.NewFake(audio.Speakers(40, tt.start))
			r := run(t, fake, tt.cmd)
			if r.code != 0 || r.stdout != "" || r.stderr != "" {
				t.Fatalf("got %+v, want code 0, no output", r)
			}
			if got, want := fake.Current(), audio.Speakers(40, tt.wantMuted); got != want {
				t.Fatalf("state %+v, want %+v", got, want)
			}
		})
	}
}

func TestToggleFlipsMuteAndLeavesTheVolume(t *testing.T) {
	fake := audio.NewFake(audio.Speakers(40, false))
	for _, wantMuted := range []bool{true, false} {
		r := run(t, fake, "toggle")
		if r.code != 0 || r.stdout != "" || r.stderr != "" {
			t.Fatalf("got %+v, want code 0, no output", r)
		}
		if got, want := fake.Current(), audio.Speakers(40, wantMuted); got != want {
			t.Fatalf("state %+v, want %+v", got, want)
		}
	}
}

func TestMuteCommandsOnDeviceWithoutMuteFail(t *testing.T) {
	for _, cmd := range []string{"mute", "unmute", "toggle"} {
		t.Run(cmd, func(t *testing.T) {
			start := audio.FixedVolume("USB DAC", false)
			fake := audio.NewFake(start)
			r := run(t, fake, cmd)
			if r.code != 1 || r.stdout != "" || r.stderr != "hush: mute not supported by device (USB DAC)\n" {
				t.Fatalf("got %+v, want code 1, no stdout, \"mute not supported by device (USB DAC)\" on stderr", r)
			}
			if fake.Current() != start {
				t.Errorf("state changed to %+v", fake.Current())
			}
		})
	}
}

func TestMuteCommandsWorkOnFixedVolumeDevice(t *testing.T) {
	fake := audio.NewFake(audio.FixedVolume("DELL U2720Q", true))
	for _, step := range []struct {
		cmd       string
		wantMuted bool
	}{{"mute", true}, {"unmute", false}, {"toggle", true}} {
		if r := run(t, fake, step.cmd); r.code != 0 || r.stdout != "" || r.stderr != "" {
			t.Fatalf("%s: got %+v, want code 0, no output", step.cmd, r)
		}
		if fake.Current().Muted != step.wantMuted {
			t.Fatalf("after %s: muted=%v, want %v", step.cmd, fake.Current().Muted, step.wantMuted)
		}
	}
}

func TestSetSetsTheVolume(t *testing.T) {
	for n := 0; n <= 100; n++ {
		fake := audio.NewFake(audio.Speakers(30, true))
		r := run(t, fake, "set", strconv.Itoa(n))
		if r.code != 0 || r.stdout != "" || r.stderr != "" {
			t.Fatalf("set %d: got %+v, want code 0 and no output", n, r)
		}
		if got := fake.Current(); got != audio.Speakers(n, true) {
			t.Fatalf("set %d: state %+v, want Volume %d and Mute unchanged", n, got, n)
		}
	}
}

func TestUpAndDownChangeTheVolume(t *testing.T) {
	tests := []struct {
		args []string
		from int
		want int
	}{
		{[]string{"up"}, 30, 35},
		{[]string{"down"}, 30, 25},
		{[]string{"up", "12"}, 30, 42},
		{[]string{"down", "12"}, 30, 18},
		{[]string{"up", "0"}, 30, 30},
		{[]string{"up"}, 98, 100},
		{[]string{"up", "500"}, 30, 100},
		{[]string{"up"}, 100, 100},
		{[]string{"down"}, 3, 0},
		{[]string{"down", "500"}, 30, 0},
		{[]string{"down"}, 0, 0},
		// The largest N there is saturates instead of wrapping round.
		{[]string{"up", "9223372036854775807"}, 30, 100},
		{[]string{"down", "9223372036854775807"}, 30, 0},
		{[]string{"up", "99999999999999999999"}, 30, 100},
		{[]string{"down", "99999999999999999999"}, 30, 0},
	}
	for _, tt := range tests {
		for _, muted := range []bool{false, true} {
			name := fmt.Sprintf("%s from %d, muted %v", strings.Join(tt.args, " "), tt.from, muted)
			t.Run(name, func(t *testing.T) {
				fake := audio.NewFake(audio.Speakers(tt.from, muted))
				r := run(t, fake, tt.args...)
				if r.code != 0 || r.stdout != "" || r.stderr != "" {
					t.Fatalf("got %+v, want code 0 and no output", r)
				}
				if got := fake.Current(); got != audio.Speakers(tt.want, muted) {
					t.Fatalf("state %+v, want Volume %d and Mute unchanged", got, tt.want)
				}
			})
		}
	}
}

func TestVolumeUsageErrorsExit2WithoutTouchingTheVolume(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"set", "150"}, `"150" is not a Volume from 0 to 100`},
		{[]string{"set", "101"}, `"101" is not a Volume from 0 to 100`},
		{[]string{"set", "-1"}, `"-1" is not a Volume from 0 to 100`},
		{[]string{"set", "abc"}, `"abc" is not a Volume from 0 to 100`},
		{[]string{"set", "4.5"}, `"4.5" is not a Volume from 0 to 100`},
		{[]string{"set"}, "set takes one argument"},
		{[]string{"set", "1", "2"}, "set takes one argument"},
		{[]string{"up", "abc"}, `up: "abc" is not a whole number`},
		{[]string{"down", "abc"}, `down: "abc" is not a whole number`},
		{[]string{"up", "-5"}, `up: "-5" is not a whole number of 0 or more`},
		{[]string{"up", "1", "2"}, "up takes at most one argument"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			fake := audio.NewFake(audio.Speakers(30, false))
			r := run(t, fake, tt.args...)
			if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, tt.want) {
				t.Fatalf("got %+v, want code 2, no stdout, %q on stderr", r, tt.want)
			}
			if fake.Current() != audio.Speakers(30, false) {
				t.Errorf("state changed to %+v", fake.Current())
			}
		})
	}
}

func TestVolumeCommandsOnFixedVolumeDeviceFail(t *testing.T) {
	for _, args := range [][]string{{"set", "40"}, {"up"}, {"down"}, {"up", "10"}, {"down", "10"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			fixed := audio.FixedVolume("DELL U2720Q", true)
			fixed.Muted = true
			fake := audio.NewFake(fixed)
			r := run(t, fake, args...)
			if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "volume fixed by device (DELL U2720Q)") {
				t.Fatalf("got %+v, want code 1, no stdout, \"volume fixed by device (DELL U2720Q)\" on stderr", r)
			}
			if fake.Current() != fixed {
				t.Errorf("state changed to %+v", fake.Current())
			}
		})
	}
}

func TestVolumeCommandsReportAudioFailure(t *testing.T) {
	for _, args := range [][]string{{"set", "40"}, {"up"}, {"down"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			fake := audio.NewFake(audio.Speakers(30, false))
			fake.Fail(errors.New("no default output device"))
			r := run(t, fake, args...)
			if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "no default output device") {
				t.Fatalf("got %+v, want code 1, no stdout, the error on stderr", r)
			}
		})
	}
}
