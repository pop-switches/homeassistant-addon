package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultConfig(t *testing.T) {
	t.Run("is empty and non-nil", func(t *testing.T) {
		cfg := NewDefaultConfig()

		assert.NotNil(t, cfg.Switches)
		assert.Empty(t, cfg.Switches)
	})

	t.Run("marshals to an empty switches object", func(t *testing.T) {
		b, err := json.Marshal(NewDefaultConfig())

		require.NoError(t, err)
		assert.JSONEq(t, `{"switches":{}}`, string(b))
	})
}
