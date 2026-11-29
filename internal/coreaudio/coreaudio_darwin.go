//go:build darwin

// Package coreaudio is the audio port's CoreAudio adapter (ADR-0003). Every
// call looks up the default output device afresh, so hush always acts on the
// current Output device.
package coreaudio

/*
#cgo LDFLAGS: -framework CoreAudio -framework CoreFoundation
#include <CoreAudio/CoreAudio.h>
#include <CoreFoundation/CoreFoundation.h>

// The virtual main volume is kAudioHardwareServiceDeviceProperty_VirtualMainVolume
// (called ...VirtualMasterVolume before the macOS 12 SDK). Both are 'vmvc'; using
// the four-char code keeps this building on either SDK without AudioToolbox.
static const AudioObjectPropertySelector hushVirtualMainVolume = 'vmvc';

static AudioObjectPropertyAddress hushAddr(AudioObjectPropertySelector sel, AudioObjectPropertyScope scope) {
	AudioObjectPropertyAddress a = { sel, scope, 0 }; // element 0: main
	return a;
}

static OSStatus hushDefaultOutput(AudioObjectID *dev) {
	AudioObjectPropertyAddress a = hushAddr(kAudioHardwarePropertyDefaultOutputDevice, kAudioObjectPropertyScopeGlobal);
	UInt32 size = sizeof(*dev);
	return AudioObjectGetPropertyData(kAudioObjectSystemObject, &a, 0, NULL, &size, dev);
}

// hushProperty reports whether the property exists and whether it is settable.
static void hushProperty(AudioObjectID dev, AudioObjectPropertySelector sel, int *has, int *settable) {
	AudioObjectPropertyAddress a = hushAddr(sel, kAudioDevicePropertyScopeOutput);
	*has = AudioObjectHasProperty(dev, &a) ? 1 : 0;
	*settable = 0;
	if (*has) {
		Boolean s = false;
		if (AudioObjectIsPropertySettable(dev, &a, &s) == noErr && s) *settable = 1;
	}
}

static OSStatus hushGetVolume(AudioObjectID dev, Float32 *v) {
	AudioObjectPropertyAddress a = hushAddr(hushVirtualMainVolume, kAudioDevicePropertyScopeOutput);
	UInt32 size = sizeof(*v);
	return AudioObjectGetPropertyData(dev, &a, 0, NULL, &size, v);
}

static OSStatus hushSetVolume(AudioObjectID dev, Float32 v) {
	AudioObjectPropertyAddress a = hushAddr(hushVirtualMainVolume, kAudioDevicePropertyScopeOutput);
	return AudioObjectSetPropertyData(dev, &a, 0, NULL, sizeof(v), &v);
}

static OSStatus hushGetMute(AudioObjectID dev, UInt32 *m) {
	AudioObjectPropertyAddress a = hushAddr(kAudioDevicePropertyMute, kAudioDevicePropertyScopeOutput);
	UInt32 size = sizeof(*m);
	return AudioObjectGetPropertyData(dev, &a, 0, NULL, &size, m);
}

static OSStatus hushSetMute(AudioObjectID dev, UInt32 m) {
	AudioObjectPropertyAddress a = hushAddr(kAudioDevicePropertyMute, kAudioDevicePropertyScopeOutput);
	return AudioObjectSetPropertyData(dev, &a, 0, NULL, sizeof(m), &m);
}

// hushGetName copies the device name as UTF-8 into buf.
static OSStatus hushGetName(AudioObjectID dev, char *buf, UInt32 len) {
	AudioObjectPropertyAddress a = hushAddr(kAudioObjectPropertyName, kAudioObjectPropertyScopeGlobal);
	CFStringRef name = NULL;
	UInt32 size = sizeof(name);
	OSStatus st = AudioObjectGetPropertyData(dev, &a, 0, NULL, &size, &name);
	if (st != noErr) return st;
	if (name == NULL) { buf[0] = 0; return noErr; }
	Boolean ok = CFStringGetCString(name, buf, len, kCFStringEncodingUTF8);
	CFRelease(name);
	if (!ok) buf[0] = 0;
	return noErr;
}
*/
import "C"

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/Kyu-seok/hush/internal/audio"
)

// Port is the CoreAudio audio port. The zero value is ready to use.
type Port struct{}

var _ audio.Port = Port{}

// New returns the CoreAudio audio port.
func New() Port { return Port{} }

func defaultOutput() (C.AudioObjectID, error) {
	var dev C.AudioObjectID
	if st := C.hushDefaultOutput(&dev); st != 0 {
		return 0, fmt.Errorf("can't find the Output device (CoreAudio error %d)", int32(st))
	}
	if dev == C.kAudioObjectUnknown {
		return 0, fmt.Errorf("no Output device")
	}
	return dev, nil
}

// State implements audio.Port.
func (Port) State() (audio.State, error) {
	dev, err := defaultOutput()
	if err != nil {
		return audio.State{}, err
	}
	var s audio.State

	buf := make([]byte, 256)
	if st := C.hushGetName(dev, (*C.char)(unsafe.Pointer(&buf[0])), C.UInt32(len(buf))); st == 0 {
		s.Device = C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
	}
	if s.Device == "" {
		s.Device = "unknown device"
	}

	if settable(dev, C.hushVirtualMainVolume) {
		var v C.Float32
		if st := C.hushGetVolume(dev, &v); st != 0 {
			return audio.State{}, fmt.Errorf("can't read the Volume of %s (CoreAudio error %d)", s.Device, int32(st))
		}
		s.Volume = toVolume(float64(v))
		s.VolumeSettable = true
	}

	if settable(dev, C.kAudioDevicePropertyMute) {
		var m C.UInt32
		if st := C.hushGetMute(dev, &m); st != 0 {
			return audio.State{}, fmt.Errorf("can't read Mute of %s (CoreAudio error %d)", s.Device, int32(st))
		}
		s.Muted = m != 0
		s.MuteSupported = true
	}
	return s, nil
}

// SetVolume implements audio.Port.
func (Port) SetVolume(volume int) error {
	if err := audio.CheckVolume(volume); err != nil {
		return err
	}
	dev, err := defaultOutput()
	if err != nil {
		return err
	}
	if !settable(dev, C.hushVirtualMainVolume) {
		return audio.ErrVolumeFixed
	}
	if st := C.hushSetVolume(dev, C.Float32(float64(volume)/100)); st != 0 {
		return fmt.Errorf("can't set the Volume (CoreAudio error %d)", int32(st))
	}
	return nil
}

// SetMute implements audio.Port.
func (Port) SetMute(muted bool) error {
	dev, err := defaultOutput()
	if err != nil {
		return err
	}
	if !settable(dev, C.kAudioDevicePropertyMute) {
		return audio.ErrMuteUnsupported
	}
	var m C.UInt32
	if muted {
		m = 1
	}
	if st := C.hushSetMute(dev, m); st != 0 {
		return fmt.Errorf("can't set Mute (CoreAudio error %d)", int32(st))
	}
	return nil
}

// settable reports whether the Output device has the property and it can be
// set. hush treats a property it can read but not set as missing: a Volume
// that can't be set is a Fixed-volume device, a Mute that can't be set is no
// Mute.
func settable(dev C.AudioObjectID, sel C.AudioObjectPropertySelector) bool {
	var has, canSet C.int
	C.hushProperty(dev, sel, &has, &canSet)
	return has != 0 && canSet != 0
}

// toVolume turns CoreAudio's 0.0–1.0 scalar into a 0–100 Volume, rounding the
// way `osascript -e 'output volume of (get volume settings)'` does.
func toVolume(scalar float64) int {
	return int(math.Max(0, math.Min(100, math.Round(scalar*100))))
}
