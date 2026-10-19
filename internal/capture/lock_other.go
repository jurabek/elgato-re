//go:build darwin || windows

package capture

func lockDevice(string) (func(), error) {
	// shortcut: only Linux shares the CLI's device lock; add OS locks for multiple controller processes.
	return func() {}, nil
}
