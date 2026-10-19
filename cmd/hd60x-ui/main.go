package main

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2/app"
	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/capture"
	"hd60x-audio/internal/ui"
)

func main() {
	if err := checkLaunch(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := hid.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "Initialize USB HID:", err)
		os.Exit(1)
	}
	configureHID()
	// Process exit releases handles; a worker may still be finishing an OS call
	// when the window closes, so do not finalize HID underneath it.
	application := app.NewWithID("io.github.hd60x.audio")
	panel := ui.New(application, &capture.Controller{})
	panel.Window.Show()
	panel.Refresh()
	application.Run()
}
