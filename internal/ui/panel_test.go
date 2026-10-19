package ui

import (
	"errors"
	"image/png"
	"os"
	"testing"

	"fyne.io/fyne/v2/test"
	"hd60x-audio/internal/capture"
)

type fakeController struct{ calls int }

func (c *fakeController) Devices() ([]capture.Device, error) { c.calls++; return nil, nil }
func (c *fakeController) Control(string, string) (capture.Result, error) {
	c.calls++
	return capture.Result{Source: "analog"}, nil
}

var cameras = []capture.Device{
	{ID: "facecam", Name: "Elgato Facecam"},
	{ID: "hd60x", Name: "Elgato HD60 X", AudioSupported: true},
}

func TestDeviceSelection(t *testing.T) {
	if got := chooseDevice(cameras, ""); got != 1 {
		t.Fatalf("must automatically prefer supported HD60 X, got %d", got)
	}
	if got := chooseDevice(cameras, "facecam"); got != 0 {
		t.Fatal("Refresh discarded the user's explicit camera choice")
	}
	if got := chooseDevice(cameras, "disconnected"); got != 1 {
		t.Fatal("did not fall back to the supported connected card")
	}
	if got := chooseDevice(nil, ""); got != -1 {
		t.Fatal("selected a nonexistent device")
	}
	if got := chooseDevice(cameras[:1], ""); got != 0 {
		t.Fatal("did not select the available unsupported camera")
	}
	labels := deviceLabels([]capture.Device{{ID: "a", Name: "Elgato HD60 X"}, {ID: "b", Name: "Elgato HD60 X"}})
	if labels[0] == labels[1] {
		t.Fatal("identical model names must still be individually selectable")
	}
}

func TestControlsFollowSelectedCameraAndVerifiedSource(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	controller := &fakeController{}
	panel := New(application, controller)
	panel.Window.Show()
	panel.showDevices(cameras, 1, capture.Result{Source: "analog"}, nil)
	if panel.device.Selected != "Elgato HD60 X" || !panel.audioBox.Visible() || panel.input.Disabled() {
		t.Fatal("HD60 X should display enabled input controls after a successful read")
	}
	if panel.audioBox.Size().Height == 0 || panel.input.Size().Width == 0 {
		t.Fatal("newly shown audio controls were not laid out")
	}
	for _, source := range []string{"analog", "hdmi"} {
		panel.showResult(capture.Result{Source: source}, nil)
		want := hdmiLabel
		if source == "analog" {
			want = analogLabel
		}
		if panel.input.Selected != want || controller.calls != 0 {
			t.Fatal("readback did not update selection or triggered another USB command")
		}
	}
	panel.setBusy(true)
	if !panel.input.Disabled() || !panel.device.Disabled() || !panel.refresh.Disabled() {
		t.Fatal("controls remain enabled during a USB operation")
	}
	panel.Refresh()
	panel.operate("analog")
	if controller.calls != 0 {
		t.Fatal("started an overlapping operation")
	}
	panel.showResult(capture.Result{}, errors.New("Card disconnected"))
	if panel.input.Selected != "" || !panel.input.Disabled() || panel.busy || panel.status.Text != "Card disconnected" {
		t.Fatal("failure left stale or enabled input controls")
	}
	panel.showDevices(cameras, 0, capture.Result{}, nil)
	if panel.audioBox.Visible() || panel.selectedID != "facecam" || !panel.input.Disabled() {
		t.Fatal("Facecam must not expose HD60 X source commands")
	}
	panel.operate("analog")
	if controller.calls != 0 {
		t.Fatal("sent an audio command to an unsupported camera")
	}
	panel.showDevices(nil, -1, capture.Result{}, errors.New("No Elgato camera found"))
	if panel.selectedID != "" || !panel.device.Disabled() || panel.audioBox.Visible() {
		t.Fatal("stale device remains after disconnect")
	}
	panel.showResult(capture.Result{Source: "invalid"}, nil)
	if panel.verified || !panel.input.Disabled() {
		t.Fatal("unknown input was treated as verified")
	}
}

func TestPanelPreview(t *testing.T) {
	path := os.Getenv("HD60X_PREVIEW")
	if path == "" {
		t.Skip("set HD60X_PREVIEW to save the offscreen window")
	}
	application := test.NewApp()
	defer application.Quit()
	panel := New(application, &fakeController{})
	panel.showDevices(cameras, 1, capture.Result{Source: "analog"}, nil)
	panel.Window.Show()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, panel.Window.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}
