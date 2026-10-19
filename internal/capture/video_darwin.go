package capture

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

func videoDevices() ([]Device, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "/usr/sbin/system_profiler", "SPCameraDataType", "SPUSBDataType", "-json").Output()
	if err != nil {
		return nil, fmt.Errorf("read macOS camera list: %w", err)
	}
	return parseMacCameras(data)
}
