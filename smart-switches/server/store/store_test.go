package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

// SQLiteSuite runs every test against a fresh database in a temp directory.
type SQLiteSuite struct {
	suite.Suite

	ctx   context.Context
	path  string
	store *SQLite
}

func TestSQLite(t *testing.T) {
	suite.Run(t, new(SQLiteSuite))
}

func (s *SQLiteSuite) SetupTest() {
	s.ctx = context.Background()
	s.path = filepath.Join(s.T().TempDir(), "test.db")
	s.store = s.open()
}

func (s *SQLiteSuite) TearDownTest() {
	// Closing twice is harmless, so tests may close or reopen s.store freely.
	s.store.Close()
}

func (s *SQLiteSuite) open() *SQLite {
	st, err := Open(s.ctx, s.path)
	s.Require().NoError(err)

	return st
}

func (s *SQLiteSuite) seed() {
	s.Require().NoError(s.store.ReplaceConfig(s.ctx, sampleConfig()))
}

func (s *SQLiteSuite) writeFile(name, content string) string {
	path := filepath.Join(s.T().TempDir(), name)
	s.Require().NoError(os.WriteFile(path, []byte(content), 0o644))

	return path
}

func sampleConfig() *config.Config {
	return &config.Config{Switches: map[string]model.Switch{
		"living-room": {Layouts: map[model.LayoutVersion]model.LayoutInstance{
			model.V9: {
				Version: model.V9,
				AreaID:  ptr("kitchen"),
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

func (s *SQLiteSuite) TestOpen() {
	s.Run("migrating twice applies each migration once", func() {
		s.store.Close()
		s.store = s.open()

		var n int
		s.Require().NoError(s.store.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n))

		migrations, err := loadMigrations()
		s.Require().NoError(err)
		s.Len(migrations, n)
	})

	s.Run("rejects a database from a newer build", func() {
		_, err := s.store.db.Exec(`INSERT INTO schema_migrations (version, name) VALUES (9999, 'future')`)
		s.Require().NoError(err)
		s.store.Close()

		_, err = Open(s.ctx, s.path)

		s.Error(err)
	})
}

func (s *SQLiteSuite) TestReplaceAndGetConfig() {
	s.Run("round trips", func() {
		want := sampleConfig()
		s.Require().NoError(s.store.ReplaceConfig(s.ctx, want))

		got, err := s.store.GetConfig(s.ctx)

		s.Require().NoError(err)
		s.Equal(want, got)
	})

	s.Run("replaces everything and cascades to buttons", func() {
		s.seed()
		s.Require().NoError(s.store.ReplaceConfig(s.ctx, config.NewDefaultConfig()))

		got, err := s.store.GetConfig(s.ctx)
		s.Require().NoError(err)
		s.Empty(got.Switches)

		var buttons int
		s.Require().NoError(s.store.db.QueryRow(`SELECT COUNT(*) FROM buttons`).Scan(&buttons))
		s.Zero(buttons)
	})

	s.Run("failure leaves the old data intact", func() {
		s.seed()

		canceled, cancel := context.WithCancel(s.ctx)
		cancel()

		s.Error(s.store.ReplaceConfig(canceled, config.NewDefaultConfig()))

		got, err := s.store.GetConfig(s.ctx)
		s.Require().NoError(err)
		s.Equal(sampleConfig(), got)
	})

	s.Run("persists across reopen", func() {
		s.seed()
		s.store.Close()
		s.store = s.open()

		got, err := s.store.GetConfig(s.ctx)

		s.Require().NoError(err)
		s.Equal(sampleConfig(), got)
	})
}

func (s *SQLiteSuite) TestGetSwitchLayout() {
	s.seed()

	s.Run("found", func() {
		layout, err := s.store.GetSwitchLayout(s.ctx, "living-room", model.V9)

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
			_, err := s.store.GetSwitchLayout(s.ctx, tc.switchName, tc.version)

			s.ErrorIs(err, tc.wantErr)
		})
	}
}

func (s *SQLiteSuite) TestGetCommand() {
	s.seed()

	s.Run("found", func() {
		cmd, err := s.store.GetCommand(s.ctx, "living-room", model.V9, "on")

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
			_, err := s.store.GetCommand(s.ctx, tc.switchName, tc.version, tc.key)

			s.ErrorIs(err, tc.wantErr)
		})
	}
}

func (s *SQLiteSuite) TestImportLegacyJSON() {
	const v2 = `{"switches":{"test":{"layouts":{"v9":{"version":"v9","buttons":{
		"on":{"cmd":"script.on","color":[0,255,0]},
		"1":{"cmd":"\"scene.x\"","color":[1,2,3]}},"flipped":true}}}}}`

	const v1 = `{"switches":{"Living Room":{"layouts":{"v6":{"5":"script.purple","WheelRoutines":null}}}}}`

	s.Run("current format is imported and the file renamed", func() {
		file := s.writeFile("switches_v2.json", v2)

		from, err := s.store.ImportLegacyJSON(s.ctx, filepath.Join(s.T().TempDir(), "missing.json"), file)

		s.Require().NoError(err)
		s.Equal(file, from)
		s.NoFileExists(file)
		s.FileExists(file + BackupSuffix)

		cmd, err := s.store.GetCommand(s.ctx, "test", model.V9, "1")
		s.Require().NoError(err)
		s.Equal("scene.x", cmd.Cmd, "double-encoded cmd should be normalized")

		layout, err := s.store.GetSwitchLayout(s.ctx, "test", model.V9)
		s.Require().NoError(err)
		s.True(layout.Flipped)
	})

	s.Run("v1 format is imported and null buttons skipped", func() {
		s.SetupTest()
		file := s.writeFile("switches.json", v1)

		_, err := s.store.ImportLegacyJSON(s.ctx, file)
		s.Require().NoError(err)

		cmd, err := s.store.GetCommand(s.ctx, "Living Room", model.V6, "5")
		s.Require().NoError(err)
		s.Equal("script.purple", cmd.Cmd)
		s.Equal([]int{0, 0, 255}, cmd.Color)

		_, err = s.store.GetCommand(s.ctx, "Living Room", model.V6, "WheelRoutines")
		s.ErrorIs(err, ErrCommandNotFound)
	})

	s.Run("a corrupt file is left untouched and errors", func() {
		s.SetupTest()
		file := s.writeFile("switches_v2.json", `{"switches": {`)

		_, err := s.store.ImportLegacyJSON(s.ctx, file)

		s.Error(err)
		s.FileExists(file)
	})

	s.Run("skips when the database already has data", func() {
		s.SetupTest()
		s.seed()
		file := s.writeFile("switches_v2.json", v2)

		from, err := s.store.ImportLegacyJSON(s.ctx, file)

		s.Require().NoError(err)
		s.Empty(from)
		s.FileExists(file)
	})

	s.Run("no files is a no-op", func() {
		s.SetupTest()

		from, err := s.store.ImportLegacyJSON(s.ctx, filepath.Join(s.T().TempDir(), "none.json"))

		s.Require().NoError(err)
		s.Empty(from)
	})
}

func (s *SQLiteSuite) TestSwitchMetadata() {
	t1 := time.Date(2026, 12, 9, 12, 0, 0, 123456789, time.UTC)
	report := model.SwitchMetadata{
		SwitchName:      "living-room",
		FirmwareVersion: "v1.2.3",
		Layout:          "v4",
		DeviceUUID:      "e6614103e7a5a437",
		LastSeen:        t1,
	}

	s.Run("round trips", func() {
		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, report))

		got, err := s.store.GetSwitchMetadata(s.ctx, "living-room")
		s.Require().NoError(err)
		s.Equal(report.FirmwareVersion, got.FirmwareVersion)
		s.Equal(report.Layout, got.Layout)
		s.Equal(report.DeviceUUID, got.DeviceUUID)
		s.True(t1.Equal(got.LastSeen), "got %s", got.LastSeen)
	})

	s.Run("unknown switch", func() {
		_, err := s.store.GetSwitchMetadata(s.ctx, "nope")

		s.ErrorIs(err, ErrMetadataNotFound)
	})

	s.Run("keeps only the latest report", func() {
		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, report))

		t2 := t1.Add(time.Minute)
		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, model.SwitchMetadata{
			SwitchName: "living-room", FirmwareVersion: "v1.3.0", LastSeen: t2,
		}))

		got, err := s.store.GetSwitchMetadata(s.ctx, "living-room")
		s.Require().NoError(err)
		s.Equal("v1.3.0", got.FirmwareVersion)
		s.Empty(got.Layout)
		s.Empty(got.DeviceUUID)
		s.True(t2.Equal(got.LastSeen))

		var n int
		s.Require().NoError(s.store.db.QueryRow(`SELECT COUNT(*) FROM switch_metadata`).Scan(&n))
		s.Equal(1, n)
	})

	s.Run("switches are independent", func() {
		other := report
		other.SwitchName = "bedroom"
		other.FirmwareVersion = "v0.9.0"

		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, report))
		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, other))

		got, err := s.store.GetSwitchMetadata(s.ctx, "living-room")
		s.Require().NoError(err)
		s.Equal("v1.2.3", got.FirmwareVersion)
	})

	s.Run("accepts a switch that is not in the config", func() {
		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, report))
	})

	s.Run("survives ReplaceConfig", func() {
		s.seed()
		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, report))

		// Saving the config from the UI deletes every row in switches.
		s.Require().NoError(s.store.ReplaceConfig(s.ctx, &config.Config{Switches: map[string]model.Switch{}}))

		got, err := s.store.GetSwitchMetadata(s.ctx, "living-room")
		s.Require().NoError(err)
		s.Equal("v1.2.3", got.FirmwareVersion)
	})

	s.Run("persists across reopening the database", func() {
		s.Require().NoError(s.store.UpsertSwitchMetadata(s.ctx, report))
		s.store.Close()
		s.store = s.open()

		got, err := s.store.GetSwitchMetadata(s.ctx, "living-room")
		s.Require().NoError(err)
		s.Equal("v1.2.3", got.FirmwareVersion)
	})
}

func ptr[T any](v T) *T { return &v }
