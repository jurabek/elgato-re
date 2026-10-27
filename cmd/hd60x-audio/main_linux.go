//go:build linux && (amd64 || arm64)

package main

import (
	"errors"
	"fmt"
	"os"

	"hd60x-audio/internal/audio"
	"hd60x-audio/internal/elgato"
)

// Linux HIDIOCGINPUT(2047): request a 2,047-byte input report.
const getInputReport = 0x87ff480a

type audioReports struct{ elgato.HIDRaw }

func (device audioReports) GetInputReport(buffer []byte) (int, error) {
	return device.Ioctl(getInputReport, buffer)
}

func controlAudio(device elgato.HIDRaw, command string) (string, error) {
	if command != "status" && command != "analog" && command != "hdmi" {
		return "", fmt.Errorf("unknown command %q: use status, analog, or hdmi", command)
	}
	// shortcut: only Rev.2 is traced; verify other models before adding IDs.
	if err := elgato.Claim(device, elgato.CaptureCard, "HD60 X Rev.2"); err != nil {
		return "", err
	}
	return audio.Control(audioReports{device}, command)
}

func run(args []string) error {
	command := ""
	if len(args) == 1 || len(args) == 2 {
		command = args[len(args)-1]
	}
	if command != "status" && command != "analog" && command != "hdmi" {
		return errors.New("usage: hd60x-audio-go [/dev/hidrawN] status|analog|hdmi")
	}
	if len(args) == 1 {
		path, err := elgato.FindHIDRaw(elgato.CaptureCard, elgato.CaptureCardInterface)
		if err != nil {
			return err
		}
		args = []string{path, command}
	}
	file, err := elgato.OpenHIDRaw(args[0])
	if err != nil {
		return err
	}
	defer file.Close() // Closing also releases the cooperative device lock.

	source, err := controlAudio(file, args[1])
	if err != nil {
		return err
	}
	fmt.Println(source)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
