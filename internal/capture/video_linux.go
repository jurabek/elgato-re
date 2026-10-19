package capture

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sstallion/go-hid"
)

func readAttribute(path, name string) string {
	value, _ := os.ReadFile(filepath.Join(path, name))
	return strings.TrimSpace(string(value))
}

func usbParent(path string) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return ""
	}
	for resolved != filepath.Dir(resolved) {
		if readAttribute(resolved, "idVendor") != "" {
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
		usb := usbParent(filepath.Join(node, "device"))
		if usb == "" || readAttribute(usb, "idVendor") != "0fd9" {
			continue
		}
		product, err := strconv.ParseUint(readAttribute(usb, "idProduct"), 16, 16)
		if err != nil {
			continue
		}
		name := readAttribute(usb, "product")
		if name == "" {
			name = readAttribute(node, "name")
		}
		result = append(result, Device{ID: usb, Name: name, product: uint16(product), serial: readAttribute(usb, "serial")})
	}
	return result, nil
}

func matchesCamera(camera Device, _ []Device, info *hid.DeviceInfo) bool {
	control := filepath.Join("/sys/class/hidraw", filepath.Base(info.Path), "device")
	return usbParent(control) == camera.ID
}
