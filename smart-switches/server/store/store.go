// Package store persists the add-on's state in a SQLite database.
package store

import (
	"context"
	"errors"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

var (
	ErrSwitchNotFound   = errors.New("switch not found")
	ErrLayoutNotFound   = errors.New("layout not configured")
	ErrCommandNotFound  = errors.New("command not configured")
	ErrMetadataNotFound = errors.New("no metadata reported")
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

	// UpsertSwitchMetadata stores md as the latest report for md.SwitchName,
	// replacing any previous one. The switch need not exist in the config.
	UpsertSwitchMetadata(ctx context.Context, md model.SwitchMetadata) error

	// GetSwitchMetadata returns ErrMetadataNotFound when the switch has never
	// reported.
	GetSwitchMetadata(ctx context.Context, switchName string) (*model.SwitchMetadata, error)

	Close() error
}
