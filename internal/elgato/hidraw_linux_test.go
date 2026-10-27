//go:build linux && (amd64 || arm64)

package elgato

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestFindHIDRaw(t *testing.T) {
	root := t.TempDir()
	sysfs := filepath.Join(root, "hidraw")
	// Real layout: hidrawN/device -> <usb device>/<interface>/<hid device>.
	makeNode := func(node, usb string, product uint16, usbInterface int) {
		hid := filepath.Join(root, "usb", usb, fmt.Sprintf("%s:1.%d", usb, usbInterface), "hid")
		for dir, attributes := range map[string]map[string]string{
			filepath.Join(root, "usb", usb): {"idVendor": fmt.Sprintf("%04x", ElgatoVendorId), "idProduct": fmt.Sprintf("%04x", product), "product": "Elgato " + usb},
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

	if nodes, err := hidrawNodes(sysfs, "/dev", CaptureCard, CaptureCardInterface); err != nil || len(nodes) != 1 || nodes[0] != (HIDRawNode{"/dev/hidraw1", "Elgato 1-1"}) {
		t.Fatalf("capture card: %+v, %v", nodes, err)
	}
	if nodes, err := hidrawNodes(sysfs, "/dev", Facecam, AnyInterface); err != nil || len(nodes) != 1 || nodes[0].Path != "/dev/hidraw2" {
		t.Fatalf("facecam: %+v, %v", nodes, err)
	}
	if nodes, _ := hidrawNodes(sysfs, "/dev", CaptureCard, AnyInterface); len(nodes) != 2 {
		t.Fatalf("both capture card interfaces should match AnyInterface: %+v", nodes)
	}
	if nodes, err := hidrawNodes(sysfs, "/dev", OriginalCaptureCard, AnyInterface); err != nil || len(nodes) != 0 {
		t.Fatalf("found a device that is not connected: %+v", nodes)
	}
	if nodes, err := hidrawNodes(filepath.Join(root, "missing"), "/dev", Facecam, AnyInterface); err != nil || len(nodes) != 0 {
		t.Fatalf("missing hidraw class should be an empty list: %v", err)
	}
}
