package capture

import (
	"fmt"
	"os"
	"syscall"
)

func lockDevice(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w. run the Linux installer (./install.sh) once and reconnect the card; then run hd60x-select without sudo", path, err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("lock capture card (another controller may be running): %w", err)
	}
	return func() { file.Close() }, nil
}
