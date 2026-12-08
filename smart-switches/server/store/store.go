// Package store persists the add-on's state in a SQLite database.
package store

import (
	"context"
	"errors"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/config"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

var (
	ErrSwitchNotFound  = errors.New("switch not found")
	ErrLayoutNotFound  = errors.New("layout not configured")
	ErrCommandNotFound = errors.New("command not configured")
)

// Store is the persistence boundary for the server. Handlers depend on this
// interface rather than on a concrete database, so new use cases can be added
// here without touching the HTTP layer's storage details.
type Store interface {
	// GetConfig returns every switch, layout and button.
	GetConfig(ctx context.Context) (*config.Config, error)

	// ReplaceConfig atomically replaces all stored switches with cfg. If it
	// fails, the previously stored config is left untouched.
	ReplaceConfig(ctx context.Context, cfg *config.Config) error

	// GetSwitchLayout returns ErrSwitchNotFound or ErrLayoutNotFound when the
	// switch or its layout does not exist.
	GetSwitchLayout(ctx context.Context, switchName string, version model.LayoutVersion) (*model.LayoutInstance, error)

	// GetCommand returns ErrSwitchNotFound, ErrLayoutNotFound or
	// ErrCommandNotFound when the respective entity does not exist.
	GetCommand(ctx context.Context, switchName string, version model.LayoutVersion, key string) (*model.Command, error)

	// AppendLogs stores log entries reported by a switch and returns how many
	// were new. Entries already stored (same seq, uptime, level and message) are
	// ignored, so a switch can safely resend entries it hasn't had acknowledged.
	// Only the newest MaxLogEntries per switch are kept. The switch need not be
	// configured.
	AppendLogs(ctx context.Context, switchName string, entries []model.LogEntry) (int, error)

	// ListLogs returns a switch's stored entries, oldest first.
	ListLogs(ctx context.Context, switchName string) ([]model.LogEntry, error)

	Close() error
}
