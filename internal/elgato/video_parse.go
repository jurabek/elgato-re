package elgato

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Parse native camera listings, not all USB devices (which would include Stream Decks).
func parseWindowsCameras(data []byte) ([]Device, error) {
	var records []struct{ ID, Name, Vendor, Product, Serial string }
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	var devices []Device
	for _, record := range records {
		vendor, vendorOK := parseID(record.Vendor, 16)
		product, productOK := parseID(record.Product, 16)
		if !vendorOK || !productOK || vendor != ElgatoVendorId {
			continue
		}
		devices = append(devices, Device{ID: record.ID, Name: record.Name, Product: product, Serial: record.Serial})
	}
	return devices, nil
}

type macUSB struct {
	Vendor   string   `json:"vendor_id"`
	Product  string   `json:"product_id"`
	Serial   string   `json:"serial_num"`
	Location string   `json:"location_id"`
	Items    []macUSB `json:"_items"`
}

var cameraIDs = regexp.MustCompile(`VendorID_(\d+) ProductID_(\d+)`)

func parseMacCameras(data []byte) ([]Device, error) {
	var report struct {
		Cameras []struct {
			Name  string `json:"_name"`
			Model string `json:"spcamera_model-id"`
			ID    string `json:"spcamera_unique-id"`
		} `json:"SPCameraDataType"`
		USB []macUSB `json:"SPUSBDataType"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}
	var devices []Device
	for _, camera := range report.Cameras {
		ids := cameraIDs.FindStringSubmatch(camera.Model)
		if len(ids) != 3 {
			continue
		}
		// system_profiler prints camera IDs in decimal.
		vendor, vendorOK := parseID(ids[1], 10)
		product, productOK := parseID(ids[2], 10)
		if !vendorOK || !productOK || vendor != ElgatoVendorId {
			continue
		}
		device := Device{ID: camera.ID, Name: camera.Name, Product: product}
		var matches []macUSB
		var visit func([]macUSB)
		visit = func(nodes []macUSB) {
			for _, node := range nodes {
				vendor, vendorOK := parseID(node.Vendor, 0)
				id, idOK := parseID(node.Product, 0)
				if vendorOK && idOK && vendor == ElgatoVendorId && id == product {
					matches = append(matches, node)
				}
				visit(node.Items)
			}
		}
		visit(report.USB)
		if len(matches) == 1 {
			device.Serial = matches[0].Serial
		} else {
			for _, match := range matches {
				location := strings.Fields(match.Location)
				if len(location) > 0 && strings.HasPrefix(strings.ToLower(camera.ID), strings.ToLower(location[0])) {
					device.Serial = match.Serial
					break
				}
			}
		}
		devices = append(devices, device)
	}
	return devices, nil
}
