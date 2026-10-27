//go:build darwin || windows

package capture

import (
	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/elgato"
)

func matchesCamera(camera elgato.Device, cameras []elgato.Device, info *hid.DeviceInfo) bool {
	return matchesSerial(camera, cameras, info)
}
