package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

// ErrInvalid is wrapped by every error Normalize returns.
var ErrInvalid = errors.New("invalid config")

// Config is the API representation of all switches. It is persisted by the
// store package.
type Config struct {
	// SwitchesV2 is keyed by device uuid (uppercase hex).
	SwitchesV2 map[string]model.SwitchV2 `json:"switchesV2"`
}

func NewDefaultConfig() *Config {
	return &Config{
		SwitchesV2: map[string]model.SwitchV2{},
	}
}

// NormalizeUUID returns the canonical form of a device uuid: trimmed and
// uppercase. Firmware sends uppercase; the metadata docs show lowercase.
func NormalizeUUID(uuid string) string {
	return strings.ToUpper(strings.TrimSpace(uuid))
}

// Normalize canonicalizes the config in place and checks it: uuids are
// uppercased and each map key must match its switch's uuid (an empty uuid is
// filled from the key); names must be non-empty and unique, ignoring case.
// Errors wrap ErrInvalid.
func (c *Config) Normalize() error {
	if c.SwitchesV2 == nil {
		c.SwitchesV2 = map[string]model.SwitchV2{}
	}

	normalized := make(map[string]model.SwitchV2, len(c.SwitchesV2))
	names := make(map[string]string, len(c.SwitchesV2))

	for key, sw := range c.SwitchesV2 {
		key = NormalizeUUID(key)
		sw.UUID = NormalizeUUID(sw.UUID)

		if sw.UUID == "" {
			sw.UUID = key
		}

		if sw.UUID == "" {
			return fmt.Errorf("%w: switch %q has no uuid", ErrInvalid, sw.Name)
		}

		if key != sw.UUID {
			return fmt.Errorf("%w: switch %q is keyed %q but has uuid %q", ErrInvalid, sw.Name, key, sw.UUID)
		}

		if _, dup := normalized[sw.UUID]; dup {
			return fmt.Errorf("%w: duplicate uuid %q", ErrInvalid, sw.UUID)
		}

		sw.Name = strings.TrimSpace(sw.Name)
		if sw.Name == "" {
			return fmt.Errorf("%w: switch %q has no name", ErrInvalid, sw.UUID)
		}

		folded := strings.ToLower(sw.Name)
		if other, dup := names[folded]; dup {
			return fmt.Errorf("%w: name %q is used by switches %q and %q", ErrInvalid, sw.Name, other, sw.UUID)
		}

		names[folded] = sw.UUID

		if sw.Buttons == nil {
			sw.Buttons = map[string]model.Command{}
		}

		normalized[sw.UUID] = sw
	}

	c.SwitchesV2 = normalized

	return nil
}
