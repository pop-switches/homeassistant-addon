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
	ErrCommandNotFound  = errors.New("command not configured")
	ErrMetadataNotFound = errors.New("no metadata reported")
	ErrDeviceNotFound   = errors.New("device not found")
)

// Store is the persistence boundary for the server. Handlers depend on this
// interface rather than on a concrete database, so new use cases can be added
// here without touching the HTTP layer's storage details.
type Store interface {
	// GetConfig returns every switch and its buttons.
	GetConfig(ctx context.Context) (*config.Config, error)

	// ReplaceConfig atomically replaces all stored switches with cfg, first
	// normalizing it in place (see config.Config.Normalize). It returns an
	// error wrapping config.ErrInvalid for an invalid cfg. If it fails, the
	// previously stored config is left untouched.
	ReplaceConfig(ctx context.Context, cfg *config.Config) error

	// GetSwitch returns ErrSwitchNotFound when no switch has the uuid.
	GetSwitch(ctx context.Context, uuid string) (*model.SwitchV2, error)

	// GetCommandByUUID returns ErrSwitchNotFound or ErrCommandNotFound when the
	// respective entity does not exist. The uuid is case-insensitive.
	GetCommandByUUID(ctx context.Context, uuid, key string) (*model.Command, error)

	// UpsertSwitchMetadata stores md as the latest report for md.DeviceUUID,
	// replacing any previous one. The device need not exist in the config.
	UpsertSwitchMetadata(ctx context.Context, md model.SwitchMetadata) error

	// GetSwitchMetadata returns ErrMetadataNotFound when the device has never
	// reported. The uuid must be normalized (see config.NormalizeUUID).
	GetSwitchMetadata(ctx context.Context, deviceUUID string) (*model.SwitchMetadata, error)

	// UpsertDevice stores d as the latest heartbeat for d.DeviceID, replacing
	// any previous one. The device id must be normalized.
	UpsertDevice(ctx context.Context, d model.Device) error

	// GetDevice returns ErrDeviceNotFound when the device never sent a
	// heartbeat. The id must be normalized (see config.NormalizeUUID).
	GetDevice(ctx context.Context, deviceID string) (*model.Device, error)

	// ListDevices returns every device that has sent a heartbeat, ordered by
	// device id.
	ListDevices(ctx context.Context) ([]model.Device, error)

	Close() error
}
