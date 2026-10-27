// Package elgato holds Elgato USB IDs and finds, opens, and verifies their Linux hidraw nodes.
package elgato

import (
	"fmt"
)

const (
	ElgatoVendorId      = 0x0fd9
	CaptureCard         = 0x008a // HD60 X Rev.2
	OriginalCaptureCard = 0x0082 // original HD60 X, not supported
	Facecam             = 0x0078

	CaptureCardInterface = 7 // the HD60 X Rev.2 USB interface that accepts audio commands
	AnyInterface         = -1
)

// IDs formats an Elgato product as vendor:product for messages.
func IDs(product uint16) string { return fmt.Sprintf("%04x:%04x", ElgatoVendorId, product) }
