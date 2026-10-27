// Command hd60x-select interactively switches an HD60 X Rev.2 between HDMI and analog audio.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/capture"
	"hd60x-audio/internal/elgato"
)

var inputs = []struct{ Label, Command string }{
	{"Analog audio", "analog"},
	{"HDMI audio", "hdmi"},
}

func main() {
	if err := run(); err != nil {
		if errors.Is(err, promptui.ErrInterrupt) || errors.Is(err, promptui.ErrEOF) {
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if err := hid.Init(); err != nil {
		return fmt.Errorf("initialize USB HID: %w", err)
	}
	configureHID()
	controller := &capture.Controller{}
	devices, err := elgato.Devices()
	if err != nil {
		return err
	}
	var cards []elgato.Device
	for _, device := range devices {
		if device.AudioSupported {
			cards = append(cards, device)
		}
	}
	if len(cards) == 0 {
		return fmt.Errorf("no Elgato HD60 X Rev.2 (%s) found; connect the card and try again", elgato.IDs(elgato.CaptureCard))
	}

	card := cards[0]
	if len(cards) > 1 {
		labels := make([]string, len(cards))
		for i, device := range cards {
			labels[i] = fmt.Sprintf("%d. %s", i+1, device.Name)
		}
		index, _, err := (&promptui.Select{Label: "Device", Items: labels}).Run()
		if err != nil {
			return err
		}
		card = cards[index]
	}

	current, err := controller.Control(card.ID, "status")
	if err != nil {
		return err
	}
	cursor := 1
	if current.Source == "analog" {
		cursor = 0
	}
	index, _, err := (&promptui.Select{
		Label:     fmt.Sprintf("%s audio input (current: %s)", card.Name, inputs[cursor].Label),
		Items:     []string{inputs[0].Label, inputs[1].Label},
		CursorPos: cursor,
	}).Run()
	if err != nil {
		return err
	}
	result, err := controller.Control(card.ID, inputs[index].Command)
	if err != nil {
		return err
	}
	if result.Source != inputs[index].Command {
		return fmt.Errorf("unexpected source %q after switching", result.Source)
	}
	fmt.Println("Verified:", inputs[index].Label)
	return nil
}
