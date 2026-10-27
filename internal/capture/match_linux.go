package capture

import (
	"path/filepath"

	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/elgato"
)

func matchesCamera(camera elgato.Device, _ []elgato.Device, info *hid.DeviceInfo) bool {
	control := filepath.Join("/sys/class/hidraw", filepath.Base(info.Path), "device")
	return elgato.USBParent(control) == camera.ID
}
