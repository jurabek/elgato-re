package capture

import "github.com/sstallion/go-hid"

func matchesSerial(camera Device, cameras []Device, info *hid.DeviceInfo) bool {
	if camera.serial != "" {
		return camera.serial == info.SerialNbr
	}
	// Without a serial, only a single camera of this model can be identified safely.
	count := 0
	for _, candidate := range cameras {
		if candidate.product == camera.product {
			count++
		}
	}
	return count == 1
}
