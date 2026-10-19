// Package capture lists Elgato USB video devices and controls supported cards.
package capture

import (
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/audio"
)

const vendorID, productID = 0x0fd9, 0x008a

// Device is a USB camera, not a video/metadata node or an unrelated HID device.
type Device struct {
	ID             string
	Name           string
	AudioSupported bool
	product        uint16
	serial         string
}

type Result struct{ Source string }

type Controller struct{ mutex sync.Mutex }

func (controller *Controller) Devices() ([]Device, error) {
	controller.mutex.Lock()
	defer controller.mutex.Unlock()
	return discoverDevices()
}

func discoverDevices() ([]Device, error) {
	devices, err := videoDevices()
	if err != nil {
		return nil, fmt.Errorf("list USB video devices: %w", err)
	}
	devices = filterDevices(devices)
	return devices, nil
}

func filterDevices(devices []Device) []Device {
	var result []Device
	seen := make(map[string]bool)
	for _, device := range devices {
		if device.ID == "" || !strings.Contains(strings.ToLower(device.Name), "elgato") || seen[device.ID] {
			continue
		}
		device.AudioSupported = device.product == productID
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

func supported(info *hid.DeviceInfo) bool {
	return info != nil && info.VendorID == vendorID && info.ProductID == productID &&
		info.BusType == hid.BusUSB && info.InterfaceNbr == 7
}

func selectHID(camera Device, cameras []Device, interfaces []*hid.DeviceInfo) (*hid.DeviceInfo, error) {
	var selected *hid.DeviceInfo
	for _, info := range interfaces {
		if !supported(info) || !matchesCamera(camera, cameras, info) {
			continue
		}
		if selected != nil && selected.Path != info.Path {
			return nil, errors.New("cannot uniquely identify the selected card's control interface; refusing to send commands")
		}
		selected = info
	}
	if selected == nil {
		return nil, errors.New("selected HD60 X control interface not found; reconnect the card and click Refresh")
	}
	return selected, nil
}

// Control rediscovers the selected physical device before every operation.
func (controller *Controller) Control(id, command string) (Result, error) {
	controller.mutex.Lock()
	defer controller.mutex.Unlock()
	if command != "status" && command != "analog" && command != "hdmi" {
		return Result{}, fmt.Errorf("unknown command %q", command)
	}
	cameras, err := discoverDevices()
	if err != nil {
		return Result{}, err
	}
	var camera *Device
	for i := range cameras {
		if cameras[i].ID == id {
			camera = &cameras[i]
			break
		}
	}
	if camera == nil {
		return Result{}, errors.New("selected camera disconnected; click Refresh")
	}
	if !camera.AudioSupported {
		return Result{}, errors.New("audio input switching is supported only for HD60 X Rev.2 (0fd9:008a)")
	}
	var interfaces []*hid.DeviceInfo
	if err := hid.Enumerate(vendorID, productID, func(info *hid.DeviceInfo) error {
		interfaces = append(interfaces, info)
		return nil
	}); err != nil {
		return Result{}, fmt.Errorf("discover control interface: %w", err)
	}
	info, err := selectHID(*camera, cameras, interfaces)
	if err != nil {
		return Result{}, err
	}
	unlock, err := lockDevice(info.Path)
	if err != nil {
		return Result{}, err
	}
	defer unlock()
	device, err := hid.OpenPath(info.Path)
	if err != nil {
		help := "Close other apps controlling the card and try again."
		if runtime.GOOS == "linux" {
			help = "Run the Linux installer (./install.sh) once, then reconnect the card. Do not run the GUI with sudo."
		}
		return Result{}, fmt.Errorf("open capture card: %w. %s", err, help)
	}
	defer device.Close()
	identity, err := device.GetDeviceInfo()
	if err != nil {
		return Result{}, fmt.Errorf("read device identity: %w", err)
	}
	if !supported(identity) || (info.SerialNbr != "" && identity.SerialNbr != info.SerialNbr) {
		return Result{}, errors.New("device identity changed or is unsupported; refusing to send commands")
	}
	source, err := audio.Control(reports{device}, command)
	return Result{Source: source}, err
}

type reports struct{ *hid.Device }

func (device reports) GetInputReport(buffer []byte) (int, error) {
	count, err := device.Device.GetInputReport(buffer)
	if err != nil {
		return count, err
	}
	// Windows may retain the numbered report prefix; never strip arbitrary bytes.
	return normalizeReply(runtime.GOOS, buffer, count), nil
}

func normalizeReply(platform string, buffer []byte, count int) int {
	if platform == "windows" && count == 3 && len(buffer) >= 3 && buffer[0] == 5 {
		copy(buffer, buffer[1:3])
		return 2
	}
	return count
}
