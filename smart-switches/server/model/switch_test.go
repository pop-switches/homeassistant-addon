package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testSwitch() Switch {
	return Switch{Layouts: map[LayoutVersion]LayoutInstance{
		V9: {
			Version: V9,
			Buttons: map[string]Command{
				"on": {Cmd: "script.on", Color: []int{0, 255, 0}},
			},
		},
	}}
}

func TestSwitchGetCommand(t *testing.T) {
	t.Run("returns the configured command", func(t *testing.T) {
		sw := testSwitch()

		cmd, err := sw.GetCommand(V9, "on")

		require.NoError(t, err)
		assert.Equal(t, "script.on", cmd.Cmd)
	})

	tests := map[string]struct {
		sw      Switch
		layout  LayoutVersion
		button  string
		wantErr bool
	}{
		"unconfigured layout":     {sw: testSwitch(), layout: V3, button: "on"},
		"unconfigured button":     {sw: testSwitch(), layout: V9, button: "off"},
		"switch with nil layouts": {sw: Switch{}, layout: V9, button: "on"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := tc.sw.GetCommand(tc.layout, tc.button)

			assert.Error(t, err)
		})
	}
}
