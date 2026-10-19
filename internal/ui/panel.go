// Package ui provides a single window for USB camera and audio input selection.
package ui

import (
	_ "embed"
	"errors"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"hd60x-audio/internal/capture"
)

const analogLabel, hdmiLabel = "Analog audio", "HDMI audio"

//go:embed icon.svg
var iconData []byte

var icon = fyne.NewStaticResource("hd60x-audio.svg", iconData)

type Controller interface {
	Devices() ([]capture.Device, error)
	Control(deviceID, command string) (capture.Result, error)
}

type Panel struct {
	Window fyne.Window

	controller     Controller
	devices        []capture.Device
	selectedID     string
	device, input  *widget.Select
	status         *widget.Label
	audioBox       *fyne.Container
	refresh        *widget.Button
	busy, updating bool
	verified       bool
}

func New(application fyne.App, controller Controller) *Panel {
	application.Settings().SetTheme(audioTheme{theme.DefaultTheme()})
	application.SetIcon(icon)
	panel := &Panel{Window: application.NewWindow("Elgato Audio Input"), controller: controller}
	panel.Window.SetMaster()
	panel.status = widget.NewLabel("Click Refresh to find Elgato USB video devices.")
	panel.status.Wrapping = fyne.TextWrapWord
	panel.device = widget.NewSelect(nil, func(string) {
		if panel.updating || panel.busy {
			return
		}
		index := panel.device.SelectedIndex()
		if index < 0 || index >= len(panel.devices) {
			return
		}
		panel.selectDevice(index)
		if panel.devices[index].AudioSupported {
			panel.operate("status")
		}
	})
	panel.device.PlaceHolder = "No Elgato video device selected"
	panel.input = widget.NewSelect([]string{analogLabel, hdmiLabel}, func(selected string) {
		if panel.updating || selected == "" {
			return
		}
		command := "hdmi"
		if selected == analogLabel {
			command = "analog"
		}
		panel.operate(command)
	})
	panel.input.PlaceHolder = "Read input with Refresh"
	panel.audioBox = container.NewVBox(widget.NewLabel("Audio Input"), panel.input)
	panel.audioBox.Hide()
	panel.refresh = widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), panel.Refresh)
	help := widget.NewLabel("Analog audio needs a cable to the card's 3.5 mm input. Capture the card's USB audio in OBS.")
	help.Wrapping = fyne.TextWrapWord
	tabBackground := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	tabBackground.CornerRadius = 10
	header := container.NewStack(tabBackground,
		container.NewPadded(widget.NewLabelWithStyle("Audio", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})))
	body := container.NewVBox(header, widget.NewLabel("Device"), panel.device,
		panel.audioBox, panel.status, widget.NewSeparator(), help)
	footer := container.NewHBox(panel.refresh, layout.NewSpacer(), widget.NewButton("Close", application.Quit))
	panel.Window.SetContent(container.New(layout.NewCustomPaddedLayout(20, 20, 24, 24),
		container.NewBorder(nil, footer, nil, nil, container.NewVScroll(body))))
	panel.Window.Resize(fyne.NewSize(480, 530))
	panel.setBusy(false)
	return panel
}

func chooseDevice(devices []capture.Device, previousID string) int {
	for index, device := range devices {
		if device.ID == previousID {
			return index
		}
	}
	for index, device := range devices {
		if device.AudioSupported {
			return index
		}
	}
	if len(devices) > 0 {
		return 0
	}
	return -1
}

func deviceLabels(devices []capture.Device) []string {
	labels := make([]string, len(devices))
	counts := make(map[string]int)
	for _, device := range devices {
		counts[device.Name]++
	}
	for i, device := range devices {
		labels[i] = device.Name
		if counts[device.Name] > 1 {
			labels[i] = fmt.Sprintf("%s (%d)", device.Name, i+1)
		}
	}
	return labels
}

// Refresh updates the camera list and only reads (never changes) the selected input.
func (panel *Panel) Refresh() {
	if panel.busy {
		return
	}
	previousID := panel.selectedID
	panel.setBusy(true)
	panel.status.SetText("Finding Elgato USB video devices…")
	go func() {
		devices, err := panel.controller.Devices()
		index := chooseDevice(devices, previousID)
		var result capture.Result
		if err == nil {
			if index < 0 {
				err = errors.New("no Elgato USB video devices found; connect a camera or capture card and click Refresh")
			} else if devices[index].AudioSupported {
				result, err = panel.controller.Control(devices[index].ID, "status")
			}
		}
		fyne.Do(func() { panel.showDevices(devices, index, result, err) })
	}()
}

func (panel *Panel) showDevices(devices []capture.Device, index int, result capture.Result, err error) {
	panel.updating = true
	panel.devices = devices
	panel.device.SetOptions(deviceLabels(devices))
	panel.device.ClearSelected()
	panel.input.ClearSelected()
	panel.selectedID = ""
	panel.audioBox.Hide()
	panel.verified = false
	if index >= 0 && index < len(devices) {
		panel.device.SetSelectedIndex(index)
		panel.selectDevice(index)
	}
	panel.updating = false
	if err != nil || (index >= 0 && index < len(devices) && devices[index].AudioSupported) {
		panel.showResult(result, err)
	} else {
		panel.setBusy(false)
	}
}

func (panel *Panel) selectDevice(index int) {
	device := panel.devices[index]
	panel.selectedID = device.ID
	panel.verified = false
	updating := panel.updating
	panel.updating = true
	panel.input.ClearSelected()
	panel.updating = updating
	if device.AudioSupported {
		panel.audioBox.Show()
		panel.status.SetText("Reading selected card…")
	} else {
		panel.audioBox.Hide()
		panel.status.SetText("Audio input switching is supported only for HD60 X Rev.2. Select that device to change HDMI / analog input.")
	}
	panel.setBusy(false)
}

func (panel *Panel) setBusy(busy bool) {
	panel.busy = busy
	panel.input.Disable()
	panel.device.Disable()
	panel.refresh.Disable()
	if !busy {
		panel.refresh.Enable()
		if len(panel.devices) > 0 {
			panel.device.Enable()
		}
		if panel.verified && panel.audioBox.Visible() {
			panel.input.Enable()
		}
	}
	// Showing or hiding a container does not relayout its ancestors in Fyne.
	panel.Window.Content().Refresh()
}

func (panel *Panel) operate(command string) {
	if panel.busy || panel.selectedID == "" || !panel.audioBox.Visible() {
		return
	}
	id := panel.selectedID
	panel.setBusy(true)
	panel.status.SetText("Communicating with the capture card…")
	go func() {
		result, err := panel.controller.Control(id, command)
		fyne.Do(func() { panel.showResult(result, err) })
	}()
}

func (panel *Panel) showResult(result capture.Result, err error) {
	if err == nil && result.Source != "analog" && result.Source != "hdmi" {
		err = fmt.Errorf("unexpected source %q; click Refresh", result.Source)
	}
	panel.updating = true
	defer func() { panel.updating = false }()
	panel.verified = err == nil
	if err != nil {
		panel.input.ClearSelected()
		panel.status.SetText(err.Error())
	} else {
		label := hdmiLabel
		if result.Source == "analog" {
			label = analogLabel
		}
		panel.input.SetSelected(label)
		panel.status.SetText("Verified: " + label)
	}
	panel.setBusy(false)
}
