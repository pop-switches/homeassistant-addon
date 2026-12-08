package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

// ConfigFileSuite points the config package at a fresh temporary file for
// every test.
type ConfigFileSuite struct {
	suite.Suite

	path string
}

func TestConfigFile(t *testing.T) {
	suite.Run(t, new(ConfigFileSuite))
}

func (s *ConfigFileSuite) SetupTest() {
	s.path = filepath.Join(s.T().TempDir(), "switches.json")
	s.T().Setenv(envConfigFile, s.path)
}

func (s *ConfigFileSuite) writeRaw(content string) {
	s.Require().NoError(os.WriteFile(s.path, []byte(content), 0o644))
}

func (s *ConfigFileSuite) TestFromFile() {
	s.Run("creates a default config when the file is missing", func() {
		cfg, err := FromFile()

		s.Require().NoError(err)
		s.NotNil(cfg.Switches)
		s.Empty(cfg.Switches)
		s.FileExists(s.path)
	})

	s.Run("rejects invalid JSON", func() {
		s.writeRaw(`{"switches": {`)

		_, err := FromFile()

		s.Error(err)
	})

	s.Run("normalizes double-encoded legacy commands", func() {
		s.writeRaw(`{"switches":{"sw":{"layouts":{"v9":{"version":"v9","flipped":false,"buttons":{
			"on":{"cmd":"\"script.on\"","color":[1,2,3]}
		}}}}}}`)

		cfg, err := FromFile()
		s.Require().NoError(err)

		sw := cfg.Switches["sw"]
		cmd, err := sw.GetCommand(model.V9, "on")
		s.Require().NoError(err)
		s.Equal("script.on", cmd.Cmd)
	})
}

func (s *ConfigFileSuite) TestWriteFile() {
	s.Run("round trips through FromFile", func() {
		want := &Config{Switches: map[string]model.Switch{
			"living-room": {Layouts: map[model.LayoutVersion]model.LayoutInstance{
				model.V9: {
					Version: model.V9,
					Flipped: true,
					Buttons: map[string]model.Command{
						"on": {Cmd: "script.on", Color: []int{0, 255, 0}},
					},
				},
			}},
		}}

		s.Require().NoError(want.WriteFile())

		got, err := FromFile()
		s.Require().NoError(err)
		s.Equal(want, got)
	})

	s.Run("truncates previous contents", func() {
		s.writeRaw(`{"switches":{"old":{"layouts":{}},"another-old-switch-with-long-name":{"layouts":{}}}}`)

		s.Require().NoError(NewDefaultConfig().WriteFile())

		cfg, err := FromFile()
		s.Require().NoError(err, "file should contain only the new config")
		s.Empty(cfg.Switches)
	})
}

func (s *ConfigFileSuite) TestConfigFile() {
	tests := map[string]struct {
		env  string
		want string
	}{
		"defaults when unset": {env: "", want: defaultConfigFile},
		"env var overrides":   {env: "/tmp/custom.json", want: "/tmp/custom.json"},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			s.T().Setenv(envConfigFile, tc.env)

			s.Equal(tc.want, configFile())
		})
	}
}
