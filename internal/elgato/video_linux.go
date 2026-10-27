package elgato

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func readAttribute(path, name string) string {
	value, _ := os.ReadFile(filepath.Join(path, name))
	return strings.TrimSpace(string(value))
}

// USBParent resolves a sysfs path to its physical USB device directory.
func USBParent(path string) string { return ancestorWith(path, "idVendor") }

// ancestorWith returns the nearest resolved sysfs directory that has the attribute.
func ancestorWith(path, attribute string) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return ""
	}
	for resolved != filepath.Dir(resolved) {
		if readAttribute(resolved, attribute) != "" {
			return resolved
		}
		resolved = filepath.Dir(resolved)
	}
	return ""
}

func videoDevices() ([]Device, error) { return linuxVideoDevices("/sys/class/video4linux") }

func linuxVideoDevices(directory string) ([]Device, error) {
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []Device
	for _, entry := range entries {
		node := filepath.Join(directory, entry.Name())
		usb := USBParent(filepath.Join(node, "device"))
		if usb == "" {
			continue
		}
		vendor, vendorOK := parseID(readAttribute(usb, "idVendor"), 16)
		product, productOK := parseID(readAttribute(usb, "idProduct"), 16)
		if !vendorOK || !productOK || vendor != ElgatoVendorId {
			continue
		}
		name := readAttribute(usb, "product")
		if name == "" {
			name = readAttribute(node, "name")
		}
		result = append(result, Device{ID: usb, Name: name, Product: product, Serial: readAttribute(usb, "serial")})
	}
	return result, nil
}
