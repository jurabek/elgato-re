package elgato

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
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
	hex := func(id uint16) string { return fmt.Sprintf("%04x", id) }
	vendor := hex(ElgatoVendorId)
	hd60x := makeUSB("capture", vendor, hex(CaptureCard), "Elgato HD60 X")
	facecam := makeUSB("camera", vendor, hex(Facecam), "Elgato Facecam")
	makeUSB("streamdeck", vendor, "0080", "Elgato Stream Deck MK.2") // No video node.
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
	if parent := USBParent(filepath.Join(videoDir, "video0", "device")); parent != hd60x {
		t.Fatalf("wrong physical USB parent: %s", parent)
	}
	if devices, err := linuxVideoDevices(filepath.Join(root, "missing")); err != nil || len(devices) != 0 {
		t.Fatalf("missing video subsystem should be an empty list: %v", err)
	}
}

func TestFindHIDRaw(t *testing.T) {
	root := t.TempDir()
	sysfs := filepath.Join(root, "hidraw")
	// Real layout: hidrawN/device -> <usb device>/<interface>/<hid device>.
	makeNode := func(node, usb string, product uint16, usbInterface int) {
		hid := filepath.Join(root, "usb", usb, fmt.Sprintf("%s:1.%d", usb, usbInterface), "hid")
		for dir, attributes := range map[string]map[string]string{
			filepath.Join(root, "usb", usb): {"idVendor": fmt.Sprintf("%04x", ElgatoVendorId), "idProduct": fmt.Sprintf("%04x", product)},
			filepath.Dir(hid):               {"bInterfaceNumber": fmt.Sprintf("%02x", usbInterface)},
		} {
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			for key, value := range attributes {
				if err := os.WriteFile(filepath.Join(dir, key), []byte(value+"\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := os.MkdirAll(hid, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(sysfs, node), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(hid, filepath.Join(sysfs, node, "device")); err != nil {
			t.Fatal(err)
		}
	}
	makeNode("hidraw0", "1-1", CaptureCard, 0)
	makeNode("hidraw1", "1-1", CaptureCard, CaptureCardInterface)
	makeNode("hidraw2", "1-2", Facecam, 4)

	if path, err := findHIDRaw(sysfs, "/dev", CaptureCard, CaptureCardInterface); err != nil || path != "/dev/hidraw1" {
		t.Fatalf("capture card: %q, %v", path, err)
	}
	if path, err := findHIDRaw(sysfs, "/dev", Facecam, AnyInterface); err != nil || path != "/dev/hidraw2" {
		t.Fatalf("facecam: %q, %v", path, err)
	}
	if _, err := findHIDRaw(sysfs, "/dev", CaptureCard, AnyInterface); err == nil {
		t.Fatal("guessed between two matching nodes")
	}
	if _, err := findHIDRaw(sysfs, "/dev", OriginalCaptureCard, AnyInterface); err == nil {
		t.Fatal("found a device that is not connected")
	}
	if _, err := findHIDRaw(filepath.Join(root, "missing"), "/dev", Facecam, AnyInterface); err == nil {
		t.Fatal("missing hidraw class should report no device")
	}
}
