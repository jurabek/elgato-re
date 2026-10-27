package capture

import (
	"os"
	"testing"

	"github.com/sstallion/go-hid"
	"hd60x-audio/internal/elgato"
)

func card(path string) *hid.DeviceInfo {
	return &hid.DeviceInfo{Path: path, VendorID: elgato.ElgatoVendorId, ProductID: elgato.CaptureCard, BusType: hid.BusUSB, InterfaceNbr: elgato.CaptureCardInterface}
}

func TestOnlySupportedControlInterfaces(t *testing.T) {
	wrongVendor, original, bluetooth, wrongInterface := card("vendor"), card("original"), card("bluetooth"), card("interface")
	wrongVendor.VendorID = 1
	original.ProductID = elgato.OriginalCaptureCard
	bluetooth.BusType = hid.BusBluetooth
	wrongInterface.InterfaceNbr = 0
	for _, rejected := range []*hid.DeviceInfo{nil, wrongVendor, original, bluetooth, wrongInterface} {
		if supported(rejected) {
			t.Fatalf("accepted unsupported device: %+v", rejected)
		}
	}
	if !supported(card("supported")) {
		t.Fatal("rejected supported control interface")
	}
}

func TestMatchIdenticalCamerasBySerial(t *testing.T) {
	first := elgato.Device{ID: "first", Product: elgato.CaptureCard, Serial: "first"}
	second := elgato.Device{ID: "second", Product: elgato.CaptureCard, Serial: "second"}
	info := card("hid")
	info.SerialNbr = "second"
	if matchesSerial(first, []elgato.Device{first, second}, info) || !matchesSerial(second, []elgato.Device{first, second}, info) {
		t.Fatal("matched the wrong physical camera")
	}
	second.Serial = ""
	if matchesSerial(second, []elgato.Device{first, second}, info) {
		t.Fatal("guessed between identical cameras with missing serials")
	}
	if !matchesSerial(second, []elgato.Device{second}, info) {
		t.Fatal("did not allow a unique model without a serial")
	}
}

func TestWindowsNumberedReply(t *testing.T) {
	for _, platform := range []string{"linux", "darwin", "windows"} {
		for _, first := range []byte{0, 5, 9} {
			buffer := []byte{first, 0, 1}
			count := normalizeReply(platform, buffer, 3)
			if platform == "windows" && first == 5 {
				if count != 2 || buffer[0] != 0 || buffer[1] != 1 {
					t.Fatalf("numbered Windows report not normalized: %v", buffer)
				}
			} else if count != 3 || buffer[0] != first {
				t.Fatalf("silently changed an unrecognized reply on %s: %v", platform, buffer)
			}
		}
	}
	buffer := []byte{0, 1}
	if count := normalizeReply("windows", buffer, 2); count != 2 || buffer[1] != 1 {
		t.Fatal("changed native two-byte reply")
	}
}

func TestInvalidCommandBeforeDiscovery(t *testing.T) {
	if _, err := (&Controller{}).Control("any", "invalid"); err == nil {
		t.Fatal("invalid command was accepted")
	}
}

func TestConnectedVideoDiscovery(t *testing.T) {
	if os.Getenv("HD60X_ENUMERATE") == "" {
		t.Skip("set HD60X_ENUMERATE to inspect connected video devices without sending commands")
	}
	devices, err := elgato.Devices()
	if err != nil || len(devices) == 0 {
		t.Fatalf("no connected Elgato cameras found: %v", err)
	}
	var interfaces []*hid.DeviceInfo
	if err := hid.Enumerate(elgato.ElgatoVendorId, elgato.CaptureCard, func(info *hid.DeviceInfo) error {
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
