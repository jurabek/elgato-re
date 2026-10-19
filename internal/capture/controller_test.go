package capture

import (
	"testing"

	"github.com/sstallion/go-hid"
)

func card(path string) *hid.DeviceInfo {
	return &hid.DeviceInfo{Path: path, VendorID: 0x0fd9, ProductID: 0x008a, BusType: hid.BusUSB, InterfaceNbr: 7}
}

func TestOnlySupportedControlInterfaces(t *testing.T) {
	wrongVendor, original, bluetooth, wrongInterface := card("vendor"), card("original"), card("bluetooth"), card("interface")
	wrongVendor.VendorID = 1
	original.ProductID = 0x0082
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
	first := Device{ID: "first", product: productID, serial: "first"}
	second := Device{ID: "second", product: productID, serial: "second"}
	info := card("hid")
	info.SerialNbr = "second"
	if matchesSerial(first, []Device{first, second}, info) || !matchesSerial(second, []Device{first, second}, info) {
		t.Fatal("matched the wrong physical camera")
	}
	second.serial = ""
	if matchesSerial(second, []Device{first, second}, info) {
		t.Fatal("guessed between identical cameras with missing serials")
	}
	if !matchesSerial(second, []Device{second}, info) {
		t.Fatal("did not allow a unique model without a serial")
	}
}

func TestFilterAndDeduplicateVideoDevices(t *testing.T) {
	devices := filterDevices([]Device{
		{ID: "capture", Name: "Elgato HD60 X", product: productID},
		{ID: "capture", Name: "Elgato HD60 X", product: productID},
		{ID: "facecam", Name: "Elgato Facecam", product: 0x0078},
		{ID: "other", Name: "Other camera", product: productID},
	})
	if len(devices) != 2 || devices[0].Name != "Elgato Facecam" || devices[0].AudioSupported || !devices[1].AudioSupported {
		t.Fatalf("wrong camera filtering or audio capabilities: %+v", devices)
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

func TestNativeCameraParsers(t *testing.T) {
	windows := []byte(`[{"ID":"camera1","Name":"Elgato HD60 X","Vendor":"0fd9","Product":"008a","Serial":"test"},{"ID":"other","Name":"Elgato Fake","Vendor":"0001","Product":"008a"}]`)
	devices, err := parseWindowsCameras(windows)
	if err != nil || len(devices) != 1 || devices[0].product != productID || devices[0].serial != "test" {
		t.Fatalf("Windows camera listing: %+v, %v", devices, err)
	}
	mac := []byte(`{"SPCameraDataType":[{"_name":"Elgato HD60 X","spcamera_model-id":"UVC Camera VendorID_4057 ProductID_138","spcamera_unique-id":"0x123400000fd9008a"}],"SPUSBDataType":[{"_items":[{"vendor_id":"0x0fd9 (Elgato)","product_id":"0x008a","serial_num":"test","location_id":"0x12340000 / 1"}]}]}`)
	devices, err = parseMacCameras(mac)
	if err != nil || len(devices) != 1 || devices[0].serial != "test" || devices[0].product != productID {
		t.Fatalf("macOS camera listing: %+v, %v", devices, err)
	}
	if _, err := parseMacCameras([]byte("invalid")); err == nil {
		t.Fatal("accepted invalid macOS listing")
	}
	if _, err := parseWindowsCameras([]byte("invalid")); err == nil {
		t.Fatal("accepted invalid Windows listing")
	}
}
