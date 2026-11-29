package commands_test

import (
	"bytes"
	"errors"
	"slices"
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
	for _, cmd := range []string{"get", "status"} {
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
	want := []string{"get", "status", "help", "version"}
	if !slices.Equal(listed, want) {
		t.Fatalf("help lists %q, want %q", listed, want)
	}
	for _, name := range listed {
		if r := run(t, port, name); r.code != 0 {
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
