//go:build darwin || windows

package capture

import "github.com/sstallion/go-hid"

func matchesCamera(camera Device, cameras []Device, info *hid.DeviceInfo) bool {
	return matchesSerial(camera, cameras, info)
}
