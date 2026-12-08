package model

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandUnmarshalJSON(t *testing.T) {
	tests := map[string]struct {
		input     string
		wantCmd   string
		wantColor []int
	}{
		"object": {
			input:     `{"cmd":"script.on","color":[0,255,0]}`,
			wantCmd:   "script.on",
			wantColor: []int{0, 255, 0},
		},
		"object without color": {
			input:   `{"cmd":"scene.movie"}`,
			wantCmd: "scene.movie",
		},
		"double-encoded cmd has its quotes stripped": {
			input:     `{"cmd":"\"script.on\"","color":[1,2,3]}`,
			wantCmd:   "script.on",
			wantColor: []int{1, 2, 3},
		},
		// Documents current behavior: the raw JSON (including its quotes)
		// becomes the command for bare-string commands.
		"legacy bare string keeps its quotes and gets the default color": {
			input:     `"script.on"`,
			wantCmd:   `"script.on"`,
			wantColor: []int{0, 0, 255},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var c Command

			require.NoError(t, json.Unmarshal([]byte(tc.input), &c))

			assert.Equal(t, tc.wantCmd, c.Cmd)
			assert.Equal(t, tc.wantColor, c.Color)
		})
	}

	t.Run("wrongly typed field is rejected", func(t *testing.T) {
		var c Command

		assert.Error(t, c.UnmarshalJSON([]byte(`{"cmd": 5}`)))
	})
}

func TestCommandMarshalRoundTrip(t *testing.T) {
	in := Command{Cmd: "script.on", Color: []int{9, 8, 7}}

	b, err := json.Marshal(in)
	require.NoError(t, err)

	var out Command
	require.NoError(t, json.Unmarshal(b, &out))

	assert.Equal(t, in, out)
}
