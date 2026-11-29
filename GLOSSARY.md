# hush

hush is a terminal volume control for a Mac, built to be driven by touch from a phone or tablet over a remote terminal session.

## Language

**Volume**:
The system output level of the Mac, shown and set as a whole number from 0 to 100.
_Avoid_: Level, gain, loudness

**Mute**:
A system-wide on/off state that silences output without changing the Volume. Muting and Volume 0 are different things.
_Avoid_: Silence

**Step**:
The amount one up or down action changes the Volume by. The default is 5.
_Avoid_: Increment, delta

**Remote**:
The interactive full-screen mode of hush (`hush` with no arguments). It stays open until quit on purpose and keeps itself in sync with the system's Volume and Mute.
_Avoid_: TUI (in user-facing text), interactive mode, UI

**Command**:
A one-shot, non-interactive invocation of hush such as `hush set 40`, which acts and exits.
_Avoid_: Subcommand (in user-facing text), CLI mode

**Output device**:
The audio device macOS is currently sending sound to, such as the built-in speakers or AirPods. hush always acts on this one device.
_Avoid_: Speaker, sink, output

**Fixed-volume device**:
An Output device whose Volume macOS can't change, such as an HDMI monitor or some USB DACs. Its Volume is set on the device itself.
_Avoid_: Unsupported device

**Volume bar**:
The horizontal meter in the Remote that shows the Volume and sets it when tapped or dragged.
_Avoid_: Slider, meter, gauge
