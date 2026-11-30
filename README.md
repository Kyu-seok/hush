# hush

hush is a terminal volume control for macOS, built to be driven by touch.
It is made for working on a Mac from an iPhone or iPad (Moshi → mosh →
herdr): turn the Mac down without walking over to it.

Run `hush` to open the **Remote**: a full-screen view with the Volume, a
Volume bar you can tap or drag, big − / + buttons, a MUTE toggle and a quit
button. It stays open until you quit it and keeps in sync with the Mac. One-shot
**Commands** such as `hush set 40` or `hush mute` cover scripts and quick
changes.

## Install

```sh
brew install Kyu-seok/tap/hush
```

Or, with Go and the Xcode Command Line Tools (`xcode-select --install`):

```sh
go install github.com/Kyu-seok/hush@latest
```

hush runs on macOS only.

## Turn on Moshi's touch mouse

Taps reach hush only when Moshi sends them as mouse clicks. In Moshi, open
**Settings → Input → Toolbar**, add the **Mouse** button, then tap it in the
toolbar to turn it on.

## Commands

This is what `hush help` prints:

```
hush: volume control for macOS, built for touch

Usage:
  hush                        open the Remote
  hush <command> [arguments]  run a Command

Commands:
  get            print the Volume (0-100)
  status         print the Volume, Mute and Output device
  set N          set the Volume to N (0-100)
  up [N]         raise the Volume by N (default 5)
  down [N]       lower the Volume by N (default 5)
  mute           turn Mute on
  unmute         turn Mute off
  toggle         flip Mute
  help           show this help (also -h, --help)
  version        print the version
```

- `get` prints a bare number, for scripts. `status` prints one line, such as
  `30% · not muted · MacBook Air speakers`.
- `up` and `down` stop at 100 and 0 instead of failing.
- Changing the Volume never changes Mute, and Mute never changes the Volume.
- Successful Commands print nothing (except `get`, `status`, `help` and
  `version`) and exit 0. A failure prints a message on stderr and exits 1. Bad
  input (`set 150`, `set abc`, an unknown Command, a missing argument) exits 2.

## The Remote

### Keys

| Key | Does |
| --- | --- |
| `↑` `k` `l` `=` `+` `→` | Volume up one Step (5) |
| `↓` `j` `h` `-` `←` | Volume down one Step (5) |
| `m` | toggle Mute |
| `q` `ctrl-c` | quit |

`enter` and `esc` do nothing, so a stray key on a phone keyboard can't close
the Remote. Pasted text is ignored too (Moshi pastes on a double-tap).

### Touch

| Control | Does |
| --- | --- |
| Volume bar | tap to jump to that Volume; drag to follow your finger (leftmost is 0, rightmost is 100) |
| `[ - ]` | Volume down one Step |
| `[ + ]` | Volume up one Step |
| `MUTE` | toggle Mute; reads `MUTED`, inverted, while Mute is on |
| `[ ✕ ]` | quit, as your finger lifts (or after a moment if you keep holding it), so the release can't print stray characters at the shell prompt |

- A control acts the moment your finger touches it, so a quick tap and a
  press-and-hold both work.
- Holding a button doesn't repeat: one press, one Step.
- Taps on empty space do nothing.
- Right-clicks are ignored (herdr uses them for its pane menu).
- A trackpad or mouse click works the same as a tap.

### Layouts

The Remote picks a layout from the terminal size; there's no mode to choose.
It switches straight away when you resize the pane or rotate the device.

- **Narrow** (under 56 columns, e.g. a phone in portrait): the controls
  stacked, with − and + side by side and a full-width MUTE. Needs at least
  24 columns and 19 rows.
- **Wide** (56 columns or more and at least 9 rows, e.g. an iPad or the Mac):
  −, the Volume, the Volume bar, + and MUTE in one row.
- **Too small**: just the Volume and a "pane too small" hint. Keys still work;
  taps do nothing.

### Fixed-volume devices

Some Output devices, such as an HDMI monitor, have a Volume macOS can't
change. On one of these:

- the Remote shows "volume fixed by device" instead of the number, and greys
  out the Volume bar and − / +, which then do nothing;
- MUTE keeps working if the device supports Mute, and is greyed out if it
  doesn't;
- `get`, `set`, `up` and `down` exit 1 with
  `hush: volume fixed by device (<device>)`; `status` says so in its line;
- `mute`, `unmute` and `toggle` still work if the device supports Mute.

## Scope

hush controls the Volume and Mute of the current Output device, and shows its
name. It doesn't do per-app volume, play/pause or switching Output devices.
macOS only.

## More

- Releasing: [docs/releasing.md](docs/releasing.md)
- License: [MIT](LICENSE)
