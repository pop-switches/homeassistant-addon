package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/config"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

// JSONSuite points the JSON store at a fresh config file for every test.
type JSONSuite struct {
	suite.Suite

	ctx  context.Context
	path string
}

func TestJSON(t *testing.T) {
	suite.Run(t, new(JSONSuite))
}

func (s *JSONSuite) SetupTest() {
	s.ctx = context.Background()
	s.path = filepath.Join(s.T().TempDir(), "switches.json")
	s.T().Setenv("SWITCHES_JSON", s.path)
}

func (s *JSONSuite) open() *JSON {
	j, err := OpenJSON()
	s.Require().NoError(err)

	return j
}

func (s *JSONSuite) seeded() *JSON {
	j := s.open()
	s.Require().NoError(j.ReplaceConfig(s.ctx, sampleConfig()))

	return j
}

func sampleConfig() *config.Config {
	return &config.Config{Switches: map[string]model.Switch{
		"living-room": {Layouts: map[model.LayoutVersion]model.LayoutInstance{
			model.V9: {
				Version: model.V9,
				Flipped: true,
				Buttons: map[string]model.Command{
					"on":  {Cmd: "script.on", Color: []int{0, 255, 0}},
					"off": {Cmd: "script.off"},
				},
			},
			model.V6: {Version: model.V6, Buttons: map[string]model.Command{}},
		}},
		"empty": {Layouts: map[model.LayoutVersion]model.LayoutInstance{}},
	}}
}

func (s *JSONSuite) TestOpenJSON() {
	s.Run("creates an empty config file when missing", func() {
		s.SetupTest()
		j := s.open()

		got, err := j.GetConfig(s.ctx)

		s.Require().NoError(err)
		s.NotNil(got.Switches)
		s.Empty(got.Switches)
		s.FileExists(s.path)
	})

	s.Run("loads an existing file", func() {
		s.SetupTest()
		s.Require().NoError(sampleConfig().WriteFile())

		got, err := s.open().GetConfig(s.ctx)

		s.Require().NoError(err)
		s.Equal(sampleConfig(), got)
	})

	s.Run("rejects an unparseable file and leaves it untouched", func() {
		s.SetupTest()
		s.Require().NoError(os.WriteFile(s.path, []byte(`{"switches": {`), 0o644))

		_, err := OpenJSON()

		s.Error(err)

		b, readErr := os.ReadFile(s.path)
		s.Require().NoError(readErr)
		s.Equal(`{"switches": {`, string(b))
	})
}

func (s *JSONSuite) TestReplaceAndGetConfig() {
	s.Run("round trips", func() {
		s.SetupTest()
		j := s.seeded()

		got, err := j.GetConfig(s.ctx)

		s.Require().NoError(err)
		s.Equal(sampleConfig(), got)
	})

	s.Run("replaces everything", func() {
		s.SetupTest()
		j := s.seeded()
		s.Require().NoError(j.ReplaceConfig(s.ctx, config.NewDefaultConfig()))

		got, err := j.GetConfig(s.ctx)

		s.Require().NoError(err)
		s.Empty(got.Switches)
	})

	s.Run("persists across reopen", func() {
		s.SetupTest()
		s.seeded()

		got, err := s.open().GetConfig(s.ctx)

		s.Require().NoError(err)
		s.Equal(sampleConfig(), got)
	})

	s.Run("failed write leaves the in-memory config intact", func() {
		s.SetupTest()
		j := s.seeded()

		// A directory in place of the file makes the write fail.
		s.Require().NoError(os.Remove(s.path))
		s.Require().NoError(os.Mkdir(s.path, 0o755))

		s.Error(j.ReplaceConfig(s.ctx, config.NewDefaultConfig()))

		got, err := j.GetConfig(s.ctx)
		s.Require().NoError(err)
		s.Equal(sampleConfig(), got)
	})

	s.Run("callers cannot modify the stored config through copies", func() {
		s.SetupTest()
		j := s.seeded()

		in := sampleConfig()
		s.Require().NoError(j.ReplaceConfig(s.ctx, in))
		in.Switches["living-room"].Layouts[model.V9].Buttons["on"].Color[0] = 99

		got, err := j.GetConfig(s.ctx)
		s.Require().NoError(err)
		got.Switches["living-room"].Layouts[model.V9].Buttons["on"].Color[1] = 99
		delete(got.Switches, "empty")

		again, err := j.GetConfig(s.ctx)
		s.Require().NoError(err)
		s.Equal(sampleConfig(), again)
	})
}

func (s *JSONSuite) TestGetSwitchLayout() {
	j := s.seeded()

	s.Run("found", func() {
		layout, err := j.GetSwitchLayout(s.ctx, "living-room", model.V9)

		s.Require().NoError(err)
		s.True(layout.Flipped)
		s.Equal(model.V9, layout.Version)
		s.Len(layout.Buttons, 2)
	})

	tests := map[string]struct {
		switchName string
		version    model.LayoutVersion
		wantErr    error
	}{
		"no switch": {switchName: "nope", version: model.V9, wantErr: ErrSwitchNotFound},
		"no layout": {switchName: "living-room", version: model.V3, wantErr: ErrLayoutNotFound},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			_, err := j.GetSwitchLayout(s.ctx, tc.switchName, tc.version)

			s.ErrorIs(err, tc.wantErr)
		})
	}
}

func (s *JSONSuite) TestGetCommand() {
	j := s.seeded()

	s.Run("found", func() {
		cmd, err := j.GetCommand(s.ctx, "living-room", model.V9, "on")

		s.Require().NoError(err)
		s.Equal("script.on", cmd.Cmd)
		s.Equal([]int{0, 255, 0}, cmd.Color)
	})

	tests := map[string]struct {
		switchName string
		version    model.LayoutVersion
		key        string
		wantErr    error
	}{
		"no switch": {switchName: "nope", version: model.V9, key: "on", wantErr: ErrSwitchNotFound},
		"no layout": {switchName: "living-room", version: model.V3, key: "on", wantErr: ErrLayoutNotFound},
		"no button": {switchName: "living-room", version: model.V9, key: "99", wantErr: ErrCommandNotFound},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			_, err := j.GetCommand(s.ctx, tc.switchName, tc.version, tc.key)

			s.ErrorIs(err, tc.wantErr)
		})
	}
}
