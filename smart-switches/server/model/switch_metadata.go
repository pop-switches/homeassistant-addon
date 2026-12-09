package model

import "time"

// SwitchMetadata is the latest metadata report received from a switch.
type SwitchMetadata struct {
	SwitchName      string
	FirmwareVersion string
	Layout          string
	DeviceUUID      string
	// LastSeen is when the server received the report (server clock).
	LastSeen time.Time
}
