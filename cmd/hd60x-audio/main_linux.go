//go:build linux && (amd64 || arm64)

package main

import (
	"errors"
	"fmt"
	"os"

	"hd60x-audio/internal/audio"
	"hd60x-audio/internal/elgato"
)

func run(args []string) error {
	command := ""
	if len(args) == 1 || len(args) == 2 {
		command = args[len(args)-1]
	}
	if command != "status" && command != "analog" && command != "hdmi" {
		return errors.New("usage: hd60x-audio-go [/dev/hidrawN] status|analog|hdmi")
	}
	path := args[0]
	if len(args) == 1 {
		var err error
		if path, err = elgato.FindHIDRaw(elgato.CaptureCard, elgato.CaptureCardInterface); err != nil {
			return err
		}
	}
	source, err := audio.ControlPath(path, command)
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
