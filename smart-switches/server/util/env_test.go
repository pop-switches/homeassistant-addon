package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnv(t *testing.T) {
	t.Setenv("SMART_SWITCHES_TEST_SET", "value")
	t.Setenv("SMART_SWITCHES_TEST_EMPTY", "")

	tests := map[string]struct {
		key, def, want string
	}{
		"set value wins":              {key: "SMART_SWITCHES_TEST_SET", def: "default", want: "value"},
		"empty falls back to default": {key: "SMART_SWITCHES_TEST_EMPTY", def: "default", want: "default"},
		"unset falls back to default": {key: "SMART_SWITCHES_TEST_UNSET", def: "default", want: "default"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, GetEnv(tc.key, tc.def))
		})
	}
}
