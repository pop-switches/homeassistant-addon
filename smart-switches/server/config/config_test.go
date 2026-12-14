package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

func TestNewDefaultConfig(t *testing.T) {
	t.Run("is empty and non-nil", func(t *testing.T) {
		cfg := NewDefaultConfig()

		assert.NotNil(t, cfg.SwitchesV2)
		assert.Empty(t, cfg.SwitchesV2)
	})

	t.Run("marshals to an empty switches object", func(t *testing.T) {
		b, err := json.Marshal(NewDefaultConfig())

		require.NoError(t, err)
		assert.JSONEq(t, `{"switchesV2":{}}`, string(b))
	})
}

func TestNormalize(t *testing.T) {
	t.Run("uppercases uuids, fills them from the key and trims names", func(t *testing.T) {
		cfg := &Config{SwitchesV2: map[string]model.SwitchV2{
			"abc123": {Name: " Kitchen "},
			"def456": {UUID: "def456", Name: "Hall"},
		}}

		require.NoError(t, cfg.Normalize())

		assert.Equal(t, "Kitchen", cfg.SwitchesV2["ABC123"].Name)
		assert.Equal(t, "ABC123", cfg.SwitchesV2["ABC123"].UUID)
		assert.Equal(t, "DEF456", cfg.SwitchesV2["DEF456"].UUID)
		assert.NotNil(t, cfg.SwitchesV2["ABC123"].Buttons)
		assert.Len(t, cfg.SwitchesV2, 2)
	})

	t.Run("nil map becomes empty", func(t *testing.T) {
		cfg := &Config{}

		require.NoError(t, cfg.Normalize())
		assert.NotNil(t, cfg.SwitchesV2)
	})

	invalid := map[string]map[string]model.SwitchV2{
		"empty name":           {"A": {Name: "  "}},
		"empty uuid":           {"": {Name: "x"}},
		"key and uuid differ":  {"A": {UUID: "B", Name: "x"}},
		"same uuid, other key": {"a": {Name: "x"}, "A": {Name: "y"}},
		"duplicate name":       {"A": {Name: "Hall"}, "B": {Name: "hall"}},
	}

	for name, switches := range invalid {
		t.Run(name, func(t *testing.T) {
			cfg := &Config{SwitchesV2: switches}

			assert.ErrorIs(t, cfg.Normalize(), ErrInvalid)
		})
	}
}
