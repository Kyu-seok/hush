// Package commands runs hush's one-shot Commands.
package commands

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Kyu-seok/hush/internal/audio"
	"github.com/Kyu-seok/hush/internal/version"
)

// errUsage marks a usage error (exit code 2) rather than an audio failure
// (exit code 1).
var errUsage = errors.New("usage error")

func usageErrorf(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errUsage}, a...)...)
}

// env is what a Command runs against.
type env struct {
	name   string   // the Command name, after resolving aliases
	args   []string // arguments after the Command name
	stdout io.Writer
	port   audio.Port
}

type command struct {
	name    string
	args    string // argument synopsis for the usage, e.g. "N"
	summary string
	run     func(env) error
}

// commandList is every Command, in the order the usage lists them. The usage
// is generated from it, so it lists exactly the Commands that exist.
var commandList []command

func init() {
	commandList = []command{
		{name: "get", summary: "print the Volume (0-100)", run: noArgs(get)},
		{name: "status", summary: "print the Volume, Mute and Output device", run: noArgs(status)},
		{name: "set", args: "N", summary: "set the Volume to N (0-100)", run: set},
		{name: "up", args: "[N]", summary: "raise the Volume by N (default 5)", run: change(+1)},
		{name: "down", args: "[N]", summary: "lower the Volume by N (default 5)", run: change(-1)},
		{name: "mute", summary: "turn Mute on", run: noArgs(setMute(true))},
		{name: "unmute", summary: "turn Mute off", run: noArgs(setMute(false))},
		{name: "toggle", summary: "flip Mute", run: noArgs(toggle)},
		{name: "help", summary: "show this help (also -h, --help)", run: noArgs(help)},
		{name: "version", summary: "print the version", run: noArgs(printVersion)},
	}
}

var aliases = map[string]string{"-h": "help", "--help": "help"}

// Run runs the Command named by args (without the program name), writing to
// stdout and stderr, and returns the exit code: 0 on success, 1 on an audio
// failure, 2 on a usage error.
func Run(args []string, stdout, stderr io.Writer, port audio.Port) int {
	if len(args) == 0 {
		io.WriteString(stderr, usage())
		return 2
	}
	err := runCommand(args, stdout, port)
	if err == nil {
		return 0
	}
	if errors.Is(err, errUsage) {
		fmt.Fprintf(stderr, "hush: %s\nRun 'hush help' for usage.\n", strings.TrimPrefix(err.Error(), errUsage.Error()+": "))
		return 2
	}
	fmt.Fprintf(stderr, "hush: %v\n", err)
	return 1
}

func runCommand(args []string, stdout io.Writer, port audio.Port) error {
	name := args[0]
	if alias, ok := aliases[name]; ok {
		name = alias
	}
	for _, c := range commandList {
		if c.name == name {
			return c.run(env{name: name, args: args[1:], stdout: stdout, port: port})
		}
	}
	return usageErrorf("unknown command %q", args[0])
}

// noArgs wraps a Command that takes no arguments.
func noArgs(run func(env) error) func(env) error {
	return func(e env) error {
		if len(e.args) > 0 {
			return usageErrorf("%s takes no arguments", e.name)
		}
		return run(e)
	}
}

func usage() string {
	var b strings.Builder
	b.WriteString("hush: volume control for macOS, built for touch\n\n")
	b.WriteString("Usage:\n  hush <command> [arguments]\n\nCommands:\n")
	for _, c := range commandList {
		fmt.Fprintf(&b, "  %-14s %s\n", strings.TrimSpace(c.name+" "+c.args), c.summary)
	}
	return b.String()
}

func help(e env) error {
	io.WriteString(e.stdout, usage())
	return nil
}

func printVersion(e env) error {
	fmt.Fprintf(e.stdout, "hush %s\n", version.String())
	return nil
}

func get(e env) error {
	s, err := e.port.State()
	if err != nil {
		return err
	}
	if !s.VolumeSettable {
		return fmt.Errorf("%w (%s)", audio.ErrVolumeFixed, s.Device)
	}
	fmt.Fprintf(e.stdout, "%d\n", s.Volume)
	return nil
}

func status(e env) error {
	s, err := e.port.State()
	if err != nil {
		return err
	}
	fmt.Fprintln(e.stdout, statusLine(s))
	return nil
}

func statusLine(s audio.State) string {
	volume := audio.ErrVolumeFixed.Error()
	if s.VolumeSettable {
		volume = fmt.Sprintf("%d%%", s.Volume)
	}
	mute := "mute not supported"
	if s.MuteSupported {
		mute = "not muted"
		if s.Muted {
			mute = "muted"
		}
	}
	return volume + " · " + mute + " · " + s.Device
}

// Step is how much up and down change the Volume when given no N.
const Step = 5

// set sets the Volume to its one argument, 0-100.
func set(e env) error {
	if len(e.args) != 1 {
		return usageErrorf("set takes one argument, a Volume from 0 to 100")
	}
	n, err := strconv.Atoi(e.args[0])
	if err != nil || n < 0 || n > 100 {
		return usageErrorf("set: %q is not a Volume from 0 to 100", e.args[0])
	}
	return setVolume(e.port, func(int) int { return n })
}

// change returns the up (sign +1) or down (sign -1) Command: it changes the
// Volume by its optional argument N (default Step), clamping to 0-100.
func change(sign int) func(env) error {
	return func(e env) error {
		by := Step
		switch len(e.args) {
		case 0:
		case 1:
			n, err := strconv.Atoi(e.args[0])
			if err != nil || n < 0 {
				return usageErrorf("%s: %q is not a whole number of 0 or more", e.name, e.args[0])
			}
			by = n
		default:
			return usageErrorf("%s takes at most one argument, the amount to change the Volume by", e.name)
		}
		return setVolume(e.port, func(v int) int { return min(max(v+sign*by, 0), 100) })
	}
}

// setVolume reads the current Volume, then sets it to next(current). It fails
// with ErrVolumeFixed, naming the device, on a Fixed-volume device.
func setVolume(port audio.Port, next func(current int) int) error {
	s, err := port.State()
	if err != nil {
		return err
	}
	if !s.VolumeSettable {
		return fmt.Errorf("%w (%s)", audio.ErrVolumeFixed, s.Device)
	}
	return port.SetVolume(next(s.Volume))
}

// setMute returns a Command that turns Mute on or off. The Volume is left
// alone: Mute and the Volume are independent.
func setMute(muted bool) func(env) error {
	return func(e env) error {
		return changeMute(e, func(bool) bool { return muted })
	}
}

func toggle(e env) error {
	return changeMute(e, func(muted bool) bool { return !muted })
}

// changeMute sets Mute to next(current Mute), failing with the Output
// device's name when it has no Mute.
func changeMute(e env, next func(muted bool) bool) error {
	s, err := e.port.State()
	if err != nil {
		return err
	}
	if !s.MuteSupported {
		return fmt.Errorf("%w (%s)", audio.ErrMuteUnsupported, s.Device)
	}
	return e.port.SetMute(next(s.Muted))
}
