//go:build linux && (amd64 || arm64)

package audio

import (
	"fmt"

	"hd60x-audio/internal/elgato"
)

// Linux HIDIOCGINPUT(2047): request a 2,047-byte input report.
const getInputReport = 0x87ff480a

type hidrawReports struct{ elgato.HIDRaw }

func (device hidrawReports) GetInputReport(buffer []byte) (int, error) {
	return device.Ioctl(getInputReport, buffer)
}

// ControlHIDRaw verifies and locks an HD60 X Rev.2 hidraw node, then runs Control.
func ControlHIDRaw(device elgato.HIDRaw, command string) (string, error) {
	if command != "status" && command != "analog" && command != "hdmi" {
		return "", fmt.Errorf("unknown command %q: use status, analog, or hdmi", command)
	}
	// shortcut: only Rev.2 is traced; verify other models before adding IDs.
	if err := elgato.Claim(device, elgato.CaptureCard, "HD60 X Rev.2"); err != nil {
		return "", err
	}
	return Control(hidrawReports{device}, command)
}

// ControlPath opens the hidraw node at path and runs ControlHIDRaw; closing releases the lock.
func ControlPath(path, command string) (string, error) {
	file, err := elgato.OpenHIDRaw(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return ControlHIDRaw(file, command)
}
