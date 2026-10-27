package elgato

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

// Walk each USB camera to its composite USB parent to obtain its product and serial.
const cameraScript = `
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$devices = @(Get-PnpDevice -PresentOnly | Where-Object {
    $_.Class -in @('Camera', 'Image') -and $_.FriendlyName -match 'Elgato'
} | ForEach-Object {
    $camera = $_
    $id = $camera.InstanceId
    for ($i = 0; $i -lt 12; $i++) {
        if ($id -match '^USB\\VID_([0-9A-F]{4})&PID_([0-9A-F]{4})\\([^\\]+)$') {
            $serial = $Matches[3]
            if ($serial.Contains('&')) { $serial = '' }
            [PSCustomObject]@{ ID = $id; Name = $camera.FriendlyName; Vendor = $Matches[1]; Product = $Matches[2]; Serial = $serial }
            break
        }
        $parent = (Get-PnpDeviceProperty -InstanceId $id -KeyName 'DEVPKEY_Device_Parent' -ErrorAction SilentlyContinue).Data
        if (!$parent -or $parent -eq $id) { break }
        $id = $parent
    }
})
ConvertTo-Json -InputObject $devices -Compress
`

func videoDevices() ([]Device, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", cameraScript)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	data, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("read Windows camera list: %w", err)
	}
	return parseWindowsCameras(data)
}
