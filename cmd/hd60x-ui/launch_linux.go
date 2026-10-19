package main

import (
	"errors"
	"os"
)

func checkLaunch() error { return checkDesktopUser(os.Geteuid()) }

func checkDesktopUser(uid int) error {
	if uid == 0 {
		return errors.New("do not run hd60x-ui with sudo: root cannot access your desktop session. Run the Linux installer (./install.sh) once, reconnect the card, then launch the app as your normal user")
	}
	return nil
}
