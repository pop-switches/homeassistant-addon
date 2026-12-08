package model

import "time"

// LogEntry is a single log line reported by a switch's firmware.
type LogEntry struct {
	// Seq is the device's monotonic counter for the entry.
	Seq int64
	// UptimeMs is the device's uptime when the entry was logged.
	UptimeMs int64
	// Level is "info", "warn" or "error".
	Level string
	// Message is the log text.
	Message string
	// Time is the estimated wall-clock time the entry was logged.
	Time time.Time
}
