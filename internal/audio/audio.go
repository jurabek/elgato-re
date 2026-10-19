// Package audio contains the observed HD60 X Rev.2 audio-selection protocol.
// Callers must verify device identity and serialize access before using Control.
package audio

import (
	"errors"
	"fmt"
	"io"
)

const (
	hdmiSource   byte = 0
	analogSource byte = 1
)

type Device interface {
	Write([]byte) (int, error)
	GetInputReport([]byte) (int, error)
}

func sendReport(device Device, report []byte) error {
	count, err := device.Write(report)
	if err != nil {
		return fmt.Errorf("send HID output report: %w", err)
	}
	if count != len(report) {
		return fmt.Errorf("send HID output report: %w", io.ErrShortWrite)
	}
	return nil
}

func readAudioSource(device Device) (byte, error) {
	// Report 6: read one byte from I2C address 0x55, register 0x08.
	query := []byte{6, 6, 7, 0x55, 1, 8, 1}
	if err := sendReport(device, query); err != nil {
		return 0, err
	}

	// The card stalls smaller requests. The first byte selects input report 5;
	// the USB reply replaces the buffer with two bytes: [0, source].
	response := make([]byte, 2047)
	response[0] = 5
	count, err := device.GetInputReport(response)
	if err != nil {
		return 0, fmt.Errorf("read HID input report: %w", err)
	}
	if count != 2 || response[0] != 0 || response[1] > analogSource {
		return 0, errors.New("unexpected audio-source response; refusing to continue")
	}
	return response[1], nil
}

func Control(device Device, command string) (string, error) {
	if command != "status" && command != "analog" && command != "hdmi" {
		return "", fmt.Errorf("unknown command %q: use status, analog, or hdmi", command)
	}
	current, err := readAudioSource(device)
	if err != nil {
		return "", err
	}

	if command != "status" {
		wanted := hdmiSource
		if command == "analog" {
			wanted = analogSource
		}
		if current != wanted {
			// Report 6: write the selected source to address 0x55, register 0x08.
			report := []byte{6, 6, 6, 0x55, 2, 8, wanted}
			if err := sendReport(device, report); err != nil {
				return "", err
			}
			current, err = readAudioSource(device)
			if err != nil {
				return "", err
			}
			if current != wanted {
				return "", errors.New("audio source did not change; readback disagrees")
			}
		}
	}
	if current == analogSource {
		return "analog", nil
	}
	return "hdmi", nil
}
