//go:build linux && (amd64 || arm64)

package elgato

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	usbBus        = 3
	getDeviceInfo = 0x80084803 // HIDIOCGRAWINFO: read an 8-byte device identity.
)

// HIDRaw is a Linux hidraw node; tests substitute a fake device.
type HIDRaw interface {
	Write([]byte) (int, error)
	Ioctl(request uintptr, buffer []byte) (int, error)
	Lock() error
}

type RawFile struct{ *os.File }

// FindHIDRaw returns the only /dev/hidrawN of product on the USB interface (or AnyInterface).
func FindHIDRaw(product uint16, usbInterface int) (string, error) {
	return findHIDRaw("/sys/class/hidraw", "/dev", product, usbInterface)
}

func findHIDRaw(sysfs, dev string, product uint16, usbInterface int) (string, error) {
	entries, err := os.ReadDir(sysfs)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	var found []string
	for _, entry := range entries {
		node := filepath.Join(sysfs, entry.Name(), "device")
		usb := USBParent(node)
		vendor, vendorOK := parseID(readAttribute(usb, "idVendor"), 16)
		actual, productOK := parseID(readAttribute(usb, "idProduct"), 16)
		if usb == "" || !vendorOK || !productOK || vendor != ElgatoVendorId || actual != product {
			continue
		}
		if usbInterface != AnyInterface {
			number, ok := parseID(readAttribute(ancestorWith(node, "bInterfaceNumber"), "bInterfaceNumber"), 16)
			if !ok || int(number) != usbInterface {
				continue
			}
		}
		found = append(found, filepath.Join(dev, entry.Name()))
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("no USB device %s found; connect it and try again", IDs(product))
	case 1:
		return found[0], nil
	default:
		// Never guess between identical devices; the user must name one.
		return "", fmt.Errorf("several %s devices found (%s); pass one as an argument", IDs(product), strings.Join(found, ", "))
	}
}

// OpenHIDRaw opens a /dev/hidrawN node without following symlinks.
func OpenHIDRaw(path string) (RawFile, error) {
	file, err := os.OpenFile(path, os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, os.ErrPermission) {
		return RawFile{}, fmt.Errorf("%w; run with sudo to access the USB device", err)
	}
	return RawFile{file}, err
}

func (device RawFile) Ioctl(request uintptr, buffer []byte) (int, error) {
	count, _, err := syscall.Syscall(syscall.SYS_IOCTL, device.Fd(), request,
		uintptr(unsafe.Pointer(&buffer[0])))
	if err != 0 {
		return 0, err
	}
	return int(count), nil
}

// Lock is released when the file is closed.
func (device RawFile) Lock() error {
	return syscall.Flock(int(device.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// Claim verifies the device is the expected USB Elgato product, then locks it.
func Claim(device HIDRaw, product uint16, name string) error {
	var identity [8]byte
	if _, err := device.Ioctl(getDeviceInfo, identity[:]); err != nil {
		return fmt.Errorf("read HID device identity: %w", err)
	}
	bus := binary.NativeEndian.Uint32(identity[0:4])
	vendor := binary.NativeEndian.Uint16(identity[4:6])
	actual := binary.NativeEndian.Uint16(identity[6:8])
	if bus != usbBus || vendor != ElgatoVendorId || actual != product {
		return fmt.Errorf("refusing device %04x:%04x on bus %d: expected USB %s (%s)",
			vendor, actual, bus, name, IDs(product))
	}
	if err := device.Lock(); err != nil {
		return fmt.Errorf("lock device (another copy may be running): %w", err)
	}
	return nil
}
