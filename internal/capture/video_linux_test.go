package capture

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sstallion/go-hid"
)

func TestLinuxCamerasArePhysicalUSBDevices(t *testing.T) {
	root := t.TempDir()
	videoDir := filepath.Join(root, "video4linux")
	if err := os.MkdirAll(videoDir, 0755); err != nil {
		t.Fatal(err)
	}
	makeUSB := func(id, vendor, product, name string) string {
		path := filepath.Join(root, "usb", id)
		if err := os.MkdirAll(filepath.Join(path, "interface"), 0755); err != nil {
			t.Fatal(err)
		}
		for key, value := range map[string]string{"idVendor": vendor, "idProduct": product, "product": name} {
			if err := os.WriteFile(filepath.Join(path, key), []byte(value+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		return path
	}
	makeVideo := func(name, usb string) {
		path := filepath.Join(videoDir, name)
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(usb, "interface"), filepath.Join(path, "device")); err != nil {
			t.Fatal(err)
		}
	}
	hd60x := makeUSB("capture", "0fd9", "008a", "Elgato HD60 X")
	facecam := makeUSB("camera", "0fd9", "0078", "Elgato Facecam")
	makeUSB("streamdeck", "0fd9", "0080", "Elgato Stream Deck MK.2") // No video node.
	other := makeUSB("other", "1234", "5678", "Other USB camera")
	makeVideo("video0", hd60x)
	makeVideo("video1", hd60x) // UVC metadata node must not duplicate the card.
	makeVideo("video2", facecam)
	makeVideo("video3", other)
	devices, err := linuxVideoDevices(videoDir)
	if err != nil {
		t.Fatal(err)
	}
	devices = filterDevices(devices)
	if len(devices) != 2 || devices[0].Name != "Elgato Facecam" || devices[1].ID != hd60x || !devices[1].AudioSupported {
		t.Fatalf("wanted only Facecam and one HD60 X, got %+v", devices)
	}
	if parent := usbParent(filepath.Join(videoDir, "video0", "device")); parent != hd60x {
		t.Fatalf("wrong physical USB parent: %s", parent)
	}
	if devices, err := linuxVideoDevices(filepath.Join(root, "missing")); err != nil || len(devices) != 0 {
		t.Fatalf("missing video subsystem should be an empty list: %v", err)
	}
}

func TestConnectedVideoDiscovery(t *testing.T) {
	if os.Getenv("HD60X_ENUMERATE") == "" {
		t.Skip("set HD60X_ENUMERATE to inspect connected video devices without sending commands")
	}
	devices, err := (&Controller{}).Devices()
	if err != nil || len(devices) == 0 {
		t.Fatalf("no connected Elgato cameras found: %v", err)
	}
	var interfaces []*hid.DeviceInfo
	if err := hid.Enumerate(vendorID, productID, func(info *hid.DeviceInfo) error {
		interfaces = append(interfaces, info)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, device := range devices {
		t.Logf("%s (audio input switching: %v)", device.Name, device.AudioSupported)
		if device.AudioSupported {
			if _, err := selectHID(device, devices, interfaces); err != nil {
				t.Fatalf("could not associate selected video device with its control interface: %v", err)
			}
		}
	}
}
