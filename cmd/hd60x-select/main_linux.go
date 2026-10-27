//go:build linux && (amd64 || arm64)

// Command hd60x-select interactively switches an HD60 X Rev.2 between HDMI and analog audio.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
	"hd60x-audio/internal/audio"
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

// control opens the card for each operation, so a replug during the prompt is re-verified.
func control(path, command string) (string, error) {
	source, err := audio.ControlPath(path, command)
	if errors.Is(err, os.ErrPermission) {
		return "", fmt.Errorf("%w\nRun ./install.sh once and reconnect the card, then run hd60x-select without sudo", err)
	}
	return source, err
}

func run() error {
	cards, err := elgato.HIDRawNodes(elgato.CaptureCard, elgato.CaptureCardInterface)
	if err != nil {
		return err
	}
	if len(cards) == 0 {
		return fmt.Errorf("no Elgato HD60 X Rev.2 (%s) found; connect the card and try again", elgato.IDs(elgato.CaptureCard))
	}

	card := cards[0]
	if len(cards) > 1 {
		labels := make([]string, len(cards))
		for i, device := range cards {
			labels[i] = fmt.Sprintf("%d. %s (%s)", i+1, device.Name, device.Path)
		}
		index, _, err := (&promptui.Select{Label: "Device", Items: labels}).Run()
		if err != nil {
			return err
		}
		card = cards[index]
	}

	current, err := control(card.Path, "status")
	if err != nil {
		return err
	}
	cursor := 1
	if current == "analog" {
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
	source, err := control(card.Path, inputs[index].Command)
	if err != nil {
		return err
	}
	if source != inputs[index].Command {
		return fmt.Errorf("unexpected source %q after switching", source)
	}
	fmt.Println("Verified:", inputs[index].Label)
	return nil
}
