//go:build linux && (amd64 || arm64)

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"hd60x-audio/internal/audio"
)

const (
	elgatoVendorID = 0x0fd9
	hd60xRev2ID    = 0x008a
	usbBus         = 3

	// Linux HIDIOCGRAWINFO: read an 8-byte device identity.
	getDeviceInfo = 0x80084803
	// Linux HIDIOCGINPUT(2047): request a 2,047-byte input report.
	getInputReport = 0x87ff480a
)

// The same USB operations are used by the real card and the fake card in tests.
type hidDevice interface {
	Write([]byte) (int, error)
	ioctl(request uintptr, buffer []byte) (int, error)
	lock() error
}

type usbDevice struct{ *os.File }

func (device usbDevice) ioctl(request uintptr, buffer []byte) (int, error) {
	count, _, err := syscall.Syscall(syscall.SYS_IOCTL, device.Fd(), request,
		uintptr(unsafe.Pointer(&buffer[0])))
	if err != 0 {
		return 0, err
	}
	return int(count), nil
}

func (device usbDevice) lock() error {
	return syscall.Flock(int(device.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

func verifyDevice(device hidDevice) error {
	var identity [8]byte
	if _, err := device.ioctl(getDeviceInfo, identity[:]); err != nil {
		return fmt.Errorf("read HID device identity: %w", err)
	}
	bus := binary.NativeEndian.Uint32(identity[0:4])
	vendor := binary.NativeEndian.Uint16(identity[4:6])
	product := binary.NativeEndian.Uint16(identity[6:8])
	// shortcut: only Rev.2 is traced; verify other models before adding IDs.
	if bus != usbBus || vendor != elgatoVendorID || product != hd60xRev2ID {
		return fmt.Errorf("refusing device %04x:%04x on bus %d: expected USB HD60 X Rev.2 (0fd9:008a)", vendor, product, bus)
	}
	return nil
}

type audioReports struct{ hidDevice }

func (device audioReports) GetInputReport(buffer []byte) (int, error) {
	return device.ioctl(getInputReport, buffer)
}

func controlAudio(device hidDevice, command string) (string, error) {
	if command != "status" && command != "analog" && command != "hdmi" {
		return "", fmt.Errorf("unknown command %q: use status, analog, or hdmi", command)
	}
	if err := verifyDevice(device); err != nil {
		return "", err
	}
	if err := device.lock(); err != nil {
		return "", fmt.Errorf("lock device (another copy may be running): %w", err)
	}
	return audio.Control(audioReports{device}, command)
}

func run(args []string) error {
	if len(args) != 2 || (args[1] != "status" && args[1] != "analog" && args[1] != "hdmi") {
		return errors.New("usage: hd60x-audio-go /dev/hidrawN status|analog|hdmi")
	}
	file, err := os.OpenFile(args[0], os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("%w; run with sudo to access the USB device", err)
		}
		return err
	}
	defer file.Close() // Closing also releases the cooperative device lock.

	source, err := controlAudio(usbDevice{file}, args[1])
	if err != nil {
		return err
	}
	fmt.Println(source)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
