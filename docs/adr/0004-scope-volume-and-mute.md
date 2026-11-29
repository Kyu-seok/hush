# Scope: Volume and Mute of the current output device

hush controls the system Volume and Mute of whatever output device macOS is currently using, and shows that device's name.

## Considered Options

- **Per-app volume: rejected permanently.** macOS has no built-in per-app gain. It needs either a third-party audio driver (as SoundSource and BackgroundMusic use) or a Core Audio process tap that re-plays audio through an aggregate device, and the tap needs a privacy permission that can't be granted from a remote shell.
- **Media play/pause: not in v1.** The only approach that works from SSH is the private MediaRemote framework, which Apple blocks for third-party callers from macOS 15.4, so an OS update would silently break it. Posting a synthetic media key needs Accessibility permission and a GUI session.
- **Switching the output device: deferred to a later version.** It works through CoreAudio, but it needs a device list, which is a second screen on a phone-sized terminal and isn't needed for the core job.
