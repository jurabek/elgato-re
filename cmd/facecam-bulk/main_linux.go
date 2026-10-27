//go:build linux && (amd64 || arm64)

// facecam-bulk switches an Elgato Facecam (elgato.Facecam) from isochronous to bulk.
// Camera Hub does this so the camera can stream through a USB hub. The camera
// disconnects and comes back with a bulk streaming endpoint. Startup mode is
// not set, so a replug can return to isochronous.
package main

import (
	"errors"
	"fmt"
	"os"

	"hd60x-audio/internal/elgato"
)

const reportSize = 1024

// Windows WriteFile prefixes report ID 0. The device then sees 00 B7 01.
// A short write does not switch the camera; the report must be 1024 bytes.
func bulkReport() []byte {
	report := make([]byte, reportSize)
	copy(report, []byte{0x00, 0x00, 0xB7, 0x01})
	return report
}

func switchBulk(device elgato.HIDRaw) error {
	if err := elgato.Claim(device, elgato.Facecam, "Facecam"); err != nil {
		return err
	}
	report := bulkReport()
	count, err := device.Write(report)
	if err != nil {
		return fmt.Errorf("send bulk-mode report: %w", err)
	}
	if count != len(report) {
		return fmt.Errorf("send bulk-mode report: short write (%d/%d)", count, len(report))
	}
	return nil
}

func run(args []string) error {
	if len(args) == 0 {
		// shortcut: Facecam's HID interface number is untraced, so any one Facecam node is accepted; Claim still verifies it.
		path, err := elgato.FindHIDRaw(elgato.Facecam, elgato.AnyInterface)
		if err != nil {
			return err
		}
		args = []string{path}
	}
	if len(args) != 1 {
		return errors.New("usage: facecam-bulk [/dev/hidrawN]")
	}
	file, err := elgato.OpenHIDRaw(args[0])
	if err != nil {
		return err
	}
	defer file.Close()
	if err := switchBulk(file); err != nil {
		return err
	}
	fmt.Println("bulk mode sent; the Facecam will disconnect and reconnect")
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
