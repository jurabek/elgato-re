package capture

import (
	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/elgato"
)

func matchesSerial(camera elgato.Device, cameras []elgato.Device, info *hid.DeviceInfo) bool {
	if camera.Serial != "" {
		return camera.Serial == info.SerialNbr
	}
	// Without a serial, only a single camera of this model can be identified safely.
	count := 0
	for _, candidate := range cameras {
		if candidate.Product == camera.Product {
			count++
		}
	}
	return count == 1
}
