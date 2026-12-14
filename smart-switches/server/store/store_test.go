package store

import (
	"context"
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

const (
	uuidLiving = "E6614103E7A5A437"
	uuidHall   = "0011223344556677"
)

func sampleConfig() *config.Config {
	return &config.Config{SwitchesV2: map[string]model.SwitchV2{
		uuidLiving: {
			UUID:          uuidLiving,
			Name:          "living-room (v9)",
			LayoutVersion: model.V9,
			AreaID:        ptr("kitchen"),
			Flipped:       true,
			Buttons: map[string]model.Command{
				"on":  {Cmd: "script.on", Color: []int{0, 255, 0}},
				"off": {Cmd: "script.off"},
			},
		},
		uuidHall: {
			UUID:          uuidHall,
			Name:          "Hall",
			LayoutVersion: model.V6,
			Buttons:       map[string]model.Command{},
		},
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
		s.Empty(got.SwitchesV2)

		var buttons int
		s.Require().NoError(s.store.db.QueryRow(`SELECT COUNT(*) FROM switches_v2_buttons`).Scan(&buttons))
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

func (s *SQLiteSuite) TestReplaceConfigValidation() {
	s.seed()

	invalid := map[string]*config.Config{
		"duplicate name": {SwitchesV2: map[string]model.SwitchV2{
			"AA": {Name: "Hall"}, "BB": {Name: "hall"},
		}},
		"empty name": {SwitchesV2: map[string]model.SwitchV2{"AA": {Name: ""}}},
	}

	for name, cfg := range invalid {
		s.Run(name, func() {
			s.ErrorIs(s.store.ReplaceConfig(s.ctx, cfg), config.ErrInvalid)

			got, err := s.store.GetConfig(s.ctx)
			s.Require().NoError(err)
			s.Equal(sampleConfig(), got, "the stored config is untouched")
		})
	}

	s.Run("uuids are normalized", func() {
		cfg := &config.Config{SwitchesV2: map[string]model.SwitchV2{
			"abcd": {Name: "x", LayoutVersion: model.V9},
		}}
		s.Require().NoError(s.store.ReplaceConfig(s.ctx, cfg))

		got, err := s.store.GetConfig(s.ctx)
		s.Require().NoError(err)
		s.Contains(got.SwitchesV2, "ABCD")
	})
}

func (s *SQLiteSuite) TestGetSwitch() {
	s.seed()

	s.Run("found", func() {
		sw, err := s.store.GetSwitch(s.ctx, uuidLiving)

		s.Require().NoError(err)
		s.Equal(sampleConfig().SwitchesV2[uuidLiving], *sw)
	})

	s.Run("uuid is case-insensitive", func() {
		sw, err := s.store.GetSwitch(s.ctx, "e6614103e7a5a437")

		s.Require().NoError(err)
		s.Equal(uuidLiving, sw.UUID)
	})

	s.Run("not found", func() {
		_, err := s.store.GetSwitch(s.ctx, "NOPE")

		s.ErrorIs(err, ErrSwitchNotFound)
	})
}

func (s *SQLiteSuite) TestGetCommandByUUID() {
	s.seed()

	s.Run("found", func() {
		cmd, err := s.store.GetCommandByUUID(s.ctx, uuidLiving, "on")

		s.Require().NoError(err)
		s.Equal("script.on", cmd.Cmd)
		s.Equal([]int{0, 255, 0}, cmd.Color)
	})

	s.Run("uuid is case-insensitive", func() {
		cmd, err := s.store.GetCommandByUUID(s.ctx, " e6614103e7a5a437 ", "off")

		s.Require().NoError(err)
		s.Equal("script.off", cmd.Cmd)
	})

	tests := map[string]struct {
		uuid, key string
		wantErr   error
	}{
		"no switch": {uuid: "NOPE", key: "on", wantErr: ErrSwitchNotFound},
		"no button": {uuid: uuidLiving, key: "99", wantErr: ErrCommandNotFound},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			_, err := s.store.GetCommandByUUID(s.ctx, tc.uuid, tc.key)

			s.ErrorIs(err, tc.wantErr)
		})
	}
}

func (s *SQLiteSuite) TestGetCommandByName() {
	s.seed()

	s.Run("found by the migrated name", func() {
		cmd, err := s.store.GetCommandByName(s.ctx, "living-room", model.V9, "on")

		s.Require().NoError(err)
		s.Equal("script.on", cmd.Cmd)
	})

	s.Run("is case-insensitive", func() {
		_, err := s.store.GetCommandByName(s.ctx, "Living-Room", model.V9, "on")

		s.NoError(err)
	})

	tests := map[string]struct {
		switchName string
		version    model.LayoutVersion
		key        string
		wantErr    error
	}{
		"no switch":      {switchName: "nope", version: model.V9, key: "on", wantErr: ErrSwitchNotFound},
		"other layout":   {switchName: "living-room", version: model.V3, key: "on", wantErr: ErrSwitchNotFound},
		"renamed switch": {switchName: "Hall", version: model.V6, key: "on", wantErr: ErrSwitchNotFound},
		"no button":      {switchName: "living-room", version: model.V9, key: "99", wantErr: ErrCommandNotFound},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			_, err := s.store.GetCommandByName(s.ctx, tc.switchName, tc.version, tc.key)

			s.ErrorIs(err, tc.wantErr)
		})
	}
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

		// Saving the config from the UI deletes every row in switches_v2.
		s.Require().NoError(s.store.ReplaceConfig(s.ctx, config.NewDefaultConfig()))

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
