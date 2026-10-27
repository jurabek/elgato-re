// Package elgato holds Elgato USB IDs and lists connected Elgato USB video devices.
package elgato

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	ElgatoVendorId      = 0x0fd9
	CaptureCard         = 0x008a // HD60 X Rev.2
	OriginalCaptureCard = 0x0082 // original HD60 X, not supported
	Facecam             = 0x0078

	CaptureCardInterface = 7 // the HD60 X Rev.2 USB interface that accepts audio commands
	AnyInterface         = -1
)

// Device is a USB camera, not a video/metadata node or an unrelated HID device.
type Device struct {
	ID             string
	Name           string
	AudioSupported bool
	Product        uint16
	Serial         string
}

// IDs formats an Elgato product as vendor:product for messages.
func IDs(product uint16) string { return fmt.Sprintf("%04x:%04x", ElgatoVendorId, product) }

// parseID reads the leading USB ID in text; base 0 accepts a 0x prefix, and trailing labels are ignored.
func parseID(text string, base int) (uint16, bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return 0, false
	}
	id, err := strconv.ParseUint(fields[0], base, 16)
	return uint16(id), err == nil
}

// Devices lists connected Elgato cameras, one entry per physical device.
func Devices() ([]Device, error) {
	devices, err := videoDevices()
	if err != nil {
		return nil, fmt.Errorf("list USB video devices: %w", err)
	}
	return filterDevices(devices), nil
}

func filterDevices(devices []Device) []Device {
	var result []Device
	seen := make(map[string]bool)
	for _, device := range devices {
		if device.ID == "" || !strings.Contains(strings.ToLower(device.Name), "elgato") || seen[device.ID] {
			continue
		}
		device.AudioSupported = device.Product == CaptureCard
		seen[device.ID] = true
		result = append(result, device)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].ID < result[j].ID
		}
		return result[i].Name < result[j].Name
	})
	return result
}
