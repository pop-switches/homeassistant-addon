package model

import "time"

// Device is the latest heartbeat received from a switch's firmware
// (ARCH-005). Devices are keyed by DeviceID and kept apart from the switch
// config: a device that matches no configured switch is "unclaimed".
type Device struct {
	// DeviceID is the uppercase hex of machine.unique_id(), the same value as
	// a switch's uuid.
	DeviceID string
	// Name is the name configured on the device.
	Name   string
	Layout string
	// Version is the firmware version the device runs.
	Version string
	// IP is the address the add-on pushes updates to.
	IP         string
	UptimeS    int64
	OTACapable bool
	// LastBootReason is one of power, ota, rollback, watchdog (free-form).
	LastBootReason string

	MAC                *string
	RSSI               *int
	FreeMem            *int64
	MicroPythonVersion *string

	// LastSeen is when the server received the heartbeat (server clock).
	LastSeen time.Time
}
