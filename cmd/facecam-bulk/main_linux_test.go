//go:build linux && (amd64 || arm64)

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

type fakeDevice struct {
	vendor, product uint16
	written         []byte
	locked          bool
}

func (device *fakeDevice) lock() error {
	device.locked = true
	return nil
}

func (device *fakeDevice) Write(report []byte) (int, error) {
	if !device.locked {
		return 0, errors.New("not locked")
	}
	device.written = append([]byte(nil), report...)
	return len(report), nil
}

func (device *fakeDevice) ioctl(request uintptr, buffer []byte) (int, error) {
	if request != getDeviceInfo || len(buffer) != 8 {
		return 0, errors.New("unexpected ioctl")
	}
	binary.NativeEndian.PutUint32(buffer[0:4], usbBus)
	binary.NativeEndian.PutUint16(buffer[4:6], device.vendor)
	binary.NativeEndian.PutUint16(buffer[6:8], device.product)
	return 0, nil
}

func TestBulkReport(t *testing.T) {
	report := bulkReport()
	if len(report) != 1024 || !bytes.Equal(report[:4], []byte{0x00, 0x00, 0xB7, 0x01}) {
		t.Fatalf("report = %d bytes % x", len(report), report[:4])
	}
	for _, b := range report[4:] {
		if b != 0 {
			t.Fatal("padding is not zero")
		}
	}
}

func TestSwitchBulk(t *testing.T) {
	device := &fakeDevice{vendor: 0x0fd9, product: 0x0078}
	if err := switchBulk(device); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(device.written, bulkReport()) {
		t.Fatalf("wrote %d bytes", len(device.written))
	}
}

func TestRefuseOtherDevice(t *testing.T) {
	device := &fakeDevice{vendor: 0x0fd9, product: 0x008a}
	if err := switchBulk(device); err == nil {
		t.Fatal("accepted HD60 X")
	}
	if device.written != nil {
		t.Fatal("wrote to the wrong device")
	}
}
