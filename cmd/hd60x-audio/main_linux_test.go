//go:build linux && (amd64 || arm64)

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"hd60x-audio/internal/audio"
	"hd60x-audio/internal/elgato"
)

type fakeDevice struct {
	t                 *testing.T
	source            byte
	bus               uint32
	vendor, product   uint16
	queries, settings int
	locked            bool
	identityError     error
	lockError         error
	writeError        error
	inputError        error
	shortWrite        bool
	responseSize      int
	badHeader         bool
	badValue          bool
	ignoreSetting     bool
	failReadback      bool
}

func newFakeDevice(t *testing.T) *fakeDevice {
	return &fakeDevice{t: t, bus: 3, vendor: elgato.ElgatoVendorId, product: elgato.CaptureCard, responseSize: 2}
}

func (device *fakeDevice) Lock() error {
	device.locked = true
	return device.lockError
}

func (device *fakeDevice) Write(report []byte) (int, error) {
	device.t.Helper()
	if !device.locked {
		device.t.Fatal("sent a command without locking the device")
	}
	if device.writeError != nil {
		return 0, device.writeError
	}
	if device.shortWrite {
		return len(report) - 1, nil
	}
	switch {
	case bytes.Equal(report, []byte{6, 6, 7, 0x55, 1, 8, 1}):
		device.queries++
	case bytes.Equal(report, []byte{6, 6, 6, 0x55, 2, 8, 0}),
		bytes.Equal(report, []byte{6, 6, 6, 0x55, 2, 8, 1}):
		device.settings++
		if !device.ignoreSetting {
			device.source = report[6]
		}
	default:
		device.t.Fatalf("unexpected output report: % x", report)
	}
	return len(report), nil
}

func (device *fakeDevice) Ioctl(request uintptr, buffer []byte) (int, error) {
	device.t.Helper()
	switch request {
	case 0x80084803:
		if len(buffer) != 8 {
			device.t.Fatalf("identity buffer has %d bytes, want 8", len(buffer))
		}
		binary.NativeEndian.PutUint32(buffer[0:4], device.bus)
		binary.NativeEndian.PutUint16(buffer[4:6], device.vendor)
		binary.NativeEndian.PutUint16(buffer[6:8], device.product)
		return 0, device.identityError
	case 0xc7ff480a:
		if len(buffer) != 2047 || buffer[0] != 5 {
			device.t.Fatal("input request must use report 5 and a 2047-byte buffer")
		}
		if device.inputError != nil {
			return 0, device.inputError
		}
		if device.failReadback && device.settings > 0 {
			return 0, syscall.EPIPE
		}
		buffer[0], buffer[1] = 0, device.source
		if device.badHeader {
			buffer[0] = 1
		}
		if device.badValue {
			buffer[1] = 2
		}
		return device.responseSize, nil
	default:
		device.t.Fatalf("unexpected ioctl: %#x", request)
		return 0, nil
	}
}

func TestAudioCommands(t *testing.T) {
	device := newFakeDevice(t)
	steps := []struct {
		command, want     string
		queries, settings int
	}{
		{"status", "hdmi", 1, 0},
		{"analog", "analog", 3, 1},
		{"analog", "analog", 4, 1},
		{"status", "analog", 5, 1},
		{"hdmi", "hdmi", 7, 2},
		{"hdmi", "hdmi", 8, 2},
	}
	for _, step := range steps {
		got, err := audio.ControlHIDRaw(device, step.command)
		if err != nil || got != step.want || device.queries != step.queries || device.settings != step.settings {
			t.Fatalf("%s: source=%q, error=%v, queries=%d, settings=%d; want %+v",
				step.command, got, err, device.queries, device.settings, step)
		}
	}
}

func TestRefuseUnsafeOrFailedOperations(t *testing.T) {
	cases := []struct {
		name      string
		configure func(*fakeDevice)
		message   string
		settings  int
	}{
		{"wrong bus", func(d *fakeDevice) { d.bus = 5 }, "refusing device", 0},
		{"wrong vendor", func(d *fakeDevice) { d.vendor = 1 }, "refusing device", 0},
		{"original HD60 X", func(d *fakeDevice) { d.product = elgato.OriginalCaptureCard }, "refusing device", 0},
		{"identity error", func(d *fakeDevice) { d.identityError = syscall.ENOTTY }, "identity", 0},
		{"locked", func(d *fakeDevice) { d.lockError = syscall.EWOULDBLOCK }, "lock device", 0},
		{"short write", func(d *fakeDevice) { d.shortWrite = true }, "short write", 0},
		{"write error", func(d *fakeDevice) { d.writeError = syscall.EIO }, "output report", 0},
		{"input error", func(d *fakeDevice) { d.inputError = syscall.EPIPE }, "input report", 0},
		{"short read", func(d *fakeDevice) { d.responseSize = 1 }, "unexpected", 0},
		{"oversized read", func(d *fakeDevice) { d.responseSize = 3 }, "unexpected", 0},
		{"bad header", func(d *fakeDevice) { d.badHeader = true }, "unexpected", 0},
		{"bad source", func(d *fakeDevice) { d.badValue = true }, "unexpected", 0},
		{"unchanged readback", func(d *fakeDevice) { d.ignoreSetting = true }, "readback disagrees", 1},
		{"failed readback", func(d *fakeDevice) { d.failReadback = true }, "input report", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			device := newFakeDevice(t)
			tc.configure(device)
			_, err := audio.ControlHIDRaw(device, "analog")
			if err == nil || !strings.Contains(err.Error(), tc.message) || device.settings != tc.settings {
				t.Fatalf("error=%v, settings=%d; want %q, settings=%d", err, device.settings, tc.message, tc.settings)
			}
			if (strings.Contains(tc.message, "refusing") || tc.message == "identity") && device.queries != 0 {
				t.Fatal("sent commands before verifying device identity")
			}
		})
	}
}

func TestInvalidCommandDoesNotTouchDevice(t *testing.T) {
	device := newFakeDevice(t)
	if _, err := audio.ControlHIDRaw(device, "invalid"); err == nil || device.locked || device.queries != 0 {
		t.Fatalf("invalid command touched device or succeeded: %v", err)
	}
}

func TestCLIValidationAndSafeOpen(t *testing.T) {
	for _, args := range [][]string{nil, {"/dev/null"}, {"/dev/null", "invalid"}, {"/dev/null", "status", "extra"}} {
		if err := run(args); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Fatalf("args=%v: expected usage error, got %v", args, err)
		}
	}
	if err := run([]string{"/dev/null", "status"}); !errors.Is(err, syscall.ENOTTY) {
		t.Fatalf("expected non-HID device rejection, got %v", err)
	}
	link := filepath.Join(t.TempDir(), "device-link")
	if err := os.Symlink("/dev/null", link); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{link, "status"}); !errors.Is(err, syscall.ELOOP) {
		t.Fatalf("expected symlink rejection, got %v", err)
	}
}
