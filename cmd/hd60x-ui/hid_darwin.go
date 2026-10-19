package main

import "github.com/sstallion/go-hid"

func configureHID() {
	// Share the HID control interface instead of seizing it from other apps.
	hid.SetOpenExclusive(false)
}
