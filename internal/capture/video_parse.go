package capture

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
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
		product, err := strconv.ParseUint(record.Product, 16, 16)
		if !strings.EqualFold(record.Vendor, "0fd9") || err != nil {
			continue
		}
		devices = append(devices, Device{ID: record.ID, Name: record.Name, product: uint16(product), serial: record.Serial})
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
		if len(ids) != 3 || ids[1] != "4057" { // 4057 = Elgato's USB vendor 0x0fd9.
			continue
		}
		product, err := strconv.ParseUint(ids[2], 10, 16)
		if err != nil {
			continue
		}
		device := Device{ID: camera.ID, Name: camera.Name, product: uint16(product)}
		var matches []macUSB
		var visit func([]macUSB)
		visit = func(nodes []macUSB) {
			for _, node := range nodes {
				if strings.HasPrefix(strings.ToLower(node.Vendor), "0x0fd9") &&
					strings.HasPrefix(strings.ToLower(node.Product), fmt.Sprintf("0x%04x", product)) {
					matches = append(matches, node)
				}
				visit(node.Items)
			}
		}
		visit(report.USB)
		if len(matches) == 1 {
			device.serial = matches[0].Serial
		} else {
			for _, match := range matches {
				location := strings.Fields(match.Location)
				if len(location) > 0 && strings.HasPrefix(strings.ToLower(camera.ID), strings.ToLower(location[0])) {
					device.serial = match.Serial
					break
				}
			}
		}
		devices = append(devices, device)
	}
	return devices, nil
}
