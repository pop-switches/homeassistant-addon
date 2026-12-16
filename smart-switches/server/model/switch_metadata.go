package model

import "time"

// SwitchMetadata is the latest metadata report received from a switch.
type SwitchMetadata struct {
	// SwitchName is the name the switch reported; informational only.
	SwitchName      string
	FirmwareVersion string
	Layout          string
	// DeviceUUID identifies the device and is the storage key (normalized).
	DeviceUUID string
	// LastSeen is when the server received the report (server clock).
	LastSeen time.Time
}
