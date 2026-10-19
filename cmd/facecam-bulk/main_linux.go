//go:build linux && (amd64 || arm64)

// facecam-bulk switches an Elgato Facecam (0fd9:0078) from isochronous to bulk.
// Camera Hub does this so the camera can stream through a USB hub. The camera
// disconnects and comes back with a bulk streaming endpoint. Startup mode is
// not set, so a replug can return to isochronous.
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	elgatoVendorID = 0x0fd9
	facecamID      = 0x0078
	usbBus         = 3
	reportSize     = 1024
	getDeviceInfo  = 0x80084803 // HIDIOCGRAWINFO
)

// Windows WriteFile prefixes report ID 0. The device then sees 00 B7 01.
// A short write does not switch the camera; the report must be 1024 bytes.
func bulkReport() []byte {
	report := make([]byte, reportSize)
	copy(report, []byte{0x00, 0x00, 0xB7, 0x01})
	return report
}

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
	if bus != usbBus || vendor != elgatoVendorID || product != facecamID {
		return fmt.Errorf("refusing device %04x:%04x on bus %d: expected USB Facecam (0fd9:0078)", vendor, product, bus)
	}
	return nil
}

func switchBulk(device hidDevice) error {
	if err := verifyDevice(device); err != nil {
		return err
	}
	if err := device.lock(); err != nil {
		return fmt.Errorf("lock device (another copy may be running): %w", err)
	}
	report := bulkReport()
	count, err := device.Write(report)
	if err != nil {
		return fmt.Errorf("send bulk-mode report: %w", err)
	}
	if count != len(report) {
		return fmt.Errorf("send bulk-mode report: short write (%d/%d)", count, len(report))
	}
	return nil
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: facecam-bulk /dev/hidrawN")
	}
	file, err := os.OpenFile(args[0], os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("%w; run with sudo to access the USB device", err)
		}
		return err
	}
	defer file.Close()
	if err := switchBulk(usbDevice{file}); err != nil {
		return err
	}
	fmt.Println("bulk mode sent; the Facecam will disconnect and reconnect")
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
