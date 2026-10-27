package elgato

import (
	"fmt"
	"testing"
)

func TestFilterAndDeduplicateVideoDevices(t *testing.T) {
	devices := filterDevices([]Device{
		{ID: "capture", Name: "Elgato HD60 X", Product: CaptureCard},
		{ID: "capture", Name: "Elgato HD60 X", Product: CaptureCard},
		{ID: "facecam", Name: "Elgato Facecam", Product: Facecam},
		{ID: "other", Name: "Other camera", Product: CaptureCard},
	})
	if len(devices) != 2 || devices[0].Name != "Elgato Facecam" || devices[0].AudioSupported || !devices[1].AudioSupported {
		t.Fatalf("wrong camera filtering or audio capabilities: %+v", devices)
	}
}

func TestNativeCameraParsers(t *testing.T) {
	windows := []byte(fmt.Sprintf(`[{"ID":"camera1","Name":"Elgato HD60 X","Vendor":"%04X","Product":"%04X","Serial":"test"},{"ID":"other","Name":"Elgato Fake","Vendor":"0001","Product":"%04X"}]`,
		ElgatoVendorId, CaptureCard, CaptureCard))
	devices, err := parseWindowsCameras(windows)
	if err != nil || len(devices) != 1 || devices[0].Product != CaptureCard || devices[0].Serial != "test" {
		t.Fatalf("Windows camera listing: %+v, %v", devices, err)
	}
	mac := []byte(fmt.Sprintf(`{"SPCameraDataType":[{"_name":"Elgato HD60 X","spcamera_model-id":"UVC Camera VendorID_%d ProductID_%d","spcamera_unique-id":"0x12340000%04x%04x"}],"SPUSBDataType":[{"_items":[{"vendor_id":"0x%04x (Elgato)","product_id":"0x%04x","serial_num":"test","location_id":"0x12340000 / 1"}]}]}`,
		ElgatoVendorId, CaptureCard, ElgatoVendorId, CaptureCard, ElgatoVendorId, CaptureCard))
	devices, err = parseMacCameras(mac)
	if err != nil || len(devices) != 1 || devices[0].Serial != "test" || devices[0].Product != CaptureCard {
		t.Fatalf("macOS camera listing: %+v, %v", devices, err)
	}
	if _, err := parseMacCameras([]byte("invalid")); err == nil {
		t.Fatal("accepted invalid macOS listing")
	}
	if _, err := parseWindowsCameras([]byte("invalid")); err == nil {
		t.Fatal("accepted invalid Windows listing")
	}
}
