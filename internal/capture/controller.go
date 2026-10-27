// Package capture controls supported Elgato capture cards.
package capture

import (
	"errors"
	"fmt"
	"runtime"
	"sync"

	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/audio"
	"hd60x-audio/internal/elgato"
)

type Result struct{ Source string }

type Controller struct{ mutex sync.Mutex }

func supported(info *hid.DeviceInfo) bool {
	return info != nil && info.VendorID == elgato.ElgatoVendorId && info.ProductID == elgato.CaptureCard &&
		info.BusType == hid.BusUSB && info.InterfaceNbr == elgato.CaptureCardInterface
}

func selectHID(camera elgato.Device, cameras []elgato.Device, interfaces []*hid.DeviceInfo) (*hid.DeviceInfo, error) {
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
		return nil, errors.New("selected HD60 X control interface not found; reconnect the card and try again")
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
	cameras, err := elgato.Devices()
	if err != nil {
		return Result{}, err
	}
	var camera *elgato.Device
	for i := range cameras {
		if cameras[i].ID == id {
			camera = &cameras[i]
			break
		}
	}
	if camera == nil {
		return Result{}, errors.New("selected camera disconnected; try again")
	}
	if !camera.AudioSupported {
		return Result{}, fmt.Errorf("audio input switching is supported only for HD60 X Rev.2 (%s)", elgato.IDs(elgato.CaptureCard))
	}
	var interfaces []*hid.DeviceInfo
	if err := hid.Enumerate(elgato.ElgatoVendorId, elgato.CaptureCard, func(info *hid.DeviceInfo) error {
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
			help = "Run the Linux installer (./install.sh) once, then reconnect the card. Then run hd60x-select without sudo."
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
