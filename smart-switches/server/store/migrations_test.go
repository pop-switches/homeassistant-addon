package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// openAt opens a raw database with only migrations up to and including `version`
// applied, so a test can seed old-format data before later migrations run.
func openAt(t *testing.T, version int) (*sql.DB, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "old.db")

	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	migrations, err := loadMigrations()
	require.NoError(t, err)

	_, err = db.Exec(`CREATE TABLE schema_migrations (
		version INTEGER NOT NULL PRIMARY KEY, name TEXT NOT NULL,
		applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`)
	require.NoError(t, err)

	for _, m := range migrations {
		if m.version > version {
			continue
		}

		require.NoError(t, applyMigration(context.Background(), db, m))
	}

	return db, path
}

func TestMigration0004(t *testing.T) {
	ctx := context.Background()
	db, path := openAt(t, 3)

	for _, stmt := range []string{
		// single layout, reported with matching layout -> migrated
		`INSERT INTO switches VALUES ('kitchen')`,
		`INSERT INTO layouts (switch_name, version, flipped, area_id) VALUES ('kitchen', 'v9', 1, 'area-1')`,
		`INSERT INTO buttons VALUES ('kitchen', 'v9', 'on', 'script.on', '[0,255,0]')`,
		`INSERT INTO buttons VALUES ('kitchen', 'v9', 'off', 'script.off', NULL)`,
		`INSERT INTO switch_metadata VALUES ('kitchen', 'v1', 'v9', 'abcdef0123456789', '2026-01-01T00:00:00Z')`,
		// two layouts, only the reported one has a device -> one migrated, one not
		`INSERT INTO switches VALUES ('hall')`,
		`INSERT INTO layouts (switch_name, version) VALUES ('hall', 'v4'), ('hall', 'v9')`,
		`INSERT INTO buttons VALUES ('hall', 'v4', '1', 'script.a', NULL), ('hall', 'v9', '1', 'script.b', NULL)`,
		`INSERT INTO switch_metadata VALUES ('hall', 'v1', 'v4', 'FFFF000011112222', '2026-01-01T00:00:00Z')`,
		// never reported -> not migrated
		`INSERT INTO switches VALUES ('garage')`,
		`INSERT INTO layouts (switch_name, version) VALUES ('garage', 'v7')`,
		// reported with no uuid -> not migrated
		`INSERT INTO switches VALUES ('porch')`,
		`INSERT INTO layouts (switch_name, version) VALUES ('porch', 'v7')`,
		`INSERT INTO switch_metadata VALUES ('porch', 'v1', 'v7', '', '2026-01-01T00:00:00Z')`,
		// switch with no layouts -> nothing to migrate
		`INSERT INTO switches VALUES ('empty')`,
	} {
		_, err := db.Exec(stmt)
		require.NoError(t, err, stmt)
	}

	require.NoError(t, db.Close())

	st, err := Open(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })

	type row struct {
		UUID, Name, Layout string
		Flipped            bool
		AreaID             sql.NullString
	}

	rows, err := st.db.Query(`SELECT uuid, name, layout_version, flipped, area_id FROM switches_v2 ORDER BY name`)
	require.NoError(t, err)

	var got []row

	for rows.Next() {
		var r row
		require.NoError(t, rows.Scan(&r.UUID, &r.Name, &r.Layout, &r.Flipped, &r.AreaID))
		got = append(got, r)
	}

	require.NoError(t, closeRows(rows))

	require.Equal(t, []row{
		{UUID: "FFFF000011112222", Name: "hall (v4)", Layout: "v4"},
		{UUID: "ABCDEF0123456789", Name: "kitchen (v9)", Layout: "v9", Flipped: true, AreaID: sql.NullString{String: "area-1", Valid: true}},
	}, got)

	var buttons int
	require.NoError(t, st.db.QueryRow(`SELECT COUNT(*) FROM switches_v2_buttons`).Scan(&buttons))
	require.Equal(t, 3, buttons) // kitchen on/off + hall v4 "1"; hall v9's button is not migrated

	var cmd, color string
	require.NoError(t, st.db.QueryRow(
		`SELECT cmd, color FROM switches_v2_buttons WHERE switch_uuid = 'ABCDEF0123456789' AND key = 'on'`).Scan(&cmd, &color))
	require.Equal(t, "script.on", cmd)
	require.Equal(t, "[0,255,0]", color)
}

func TestMigration0004DuplicateUUID(t *testing.T) {
	ctx := context.Background()
	db, path := openAt(t, 3)

	for _, stmt := range []string{
		`INSERT INTO switches VALUES ('a'), ('b')`,
		`INSERT INTO layouts (switch_name, version) VALUES ('a', 'v9'), ('b', 'v9')`,
		`INSERT INTO buttons VALUES ('a', 'v9', 'on', 'script.a', NULL), ('b', 'v9', 'on', 'script.b', NULL)`,
		// a device that was renamed: both names reported the same uuid
		`INSERT INTO switch_metadata VALUES ('a', 'v1', 'v9', 'aaaa', '2026-01-01T00:00:00Z'), ('b', 'v1', 'v9', 'AAAA', '2026-01-02T00:00:00Z')`,
	} {
		_, err := db.Exec(stmt)
		require.NoError(t, err, stmt)
	}

	require.NoError(t, db.Close())

	st, err := Open(ctx, path) // must not fail the whole migration
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })

	var n int
	require.NoError(t, st.db.QueryRow(`SELECT COUNT(*) FROM switches_v2`).Scan(&n))
	require.Equal(t, 1, n)

	// Exactly the surviving row's button is copied, not the loser's.
	require.NoError(t, st.db.QueryRow(`SELECT COUNT(*) FROM switches_v2_buttons`).Scan(&n))
	require.Equal(t, 1, n)

}

func TestMigration0005(t *testing.T) {
	ctx := context.Background()

	db, path := openAt(t, 4)

	for _, stmt := range []string{
		`INSERT INTO switches VALUES ('kitchen')`,
		`INSERT INTO layouts (switch_name, version) VALUES ('kitchen', 'v9')`,
		`INSERT INTO buttons VALUES ('kitchen', 'v9', 'on', 'script.on', NULL)`,
		`INSERT INTO switch_metadata VALUES ('kitchen', 'v1', 'v9', 'ABCD', '2026-01-01T00:00:00Z')`,
		`INSERT INTO switches_v2 (uuid, name, layout_version) VALUES ('ABCD', 'kitchen (v9)', 'v9')`,
		`INSERT INTO switches_v2_buttons VALUES ('ABCD', 'on', 'script.on', NULL)`,
	} {
		_, err := db.Exec(stmt)
		require.NoError(t, err, stmt)
	}

	require.NoError(t, db.Close())

	st, err := Open(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })

	for _, old := range []string{"switches", "layouts", "buttons"} {
		var n int
		require.NoError(t, st.db.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, old).Scan(&n))
		require.Zero(t, n, "%s should be dropped", old)
	}

	cfg, err := st.GetConfig(ctx)
	require.NoError(t, err)
	require.Len(t, cfg.SwitchesV2, 1, "switches_v2 is untouched")
	require.Equal(t, "script.on", cfg.SwitchesV2["ABCD"].Buttons["on"].Cmd)

	md, err := st.GetSwitchMetadata(ctx, "ABCD")
	require.NoError(t, err, "metadata is carried through 0006")
	require.Equal(t, "ABCD", md.DeviceUUID)

	// The next start has nothing left to apply.
	require.NoError(t, st.Close())

	st, err = Open(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })

	migrations, err := loadMigrations()
	require.NoError(t, err)

	var applied int
	require.NoError(t, st.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&applied))
	require.Equal(t, len(migrations), applied)
}

func TestMigration0006(t *testing.T) {
	ctx := context.Background()

	db, path := openAt(t, 5)

	for _, stmt := range []string{
		// has a uuid -> migrated, uuid normalized
		`INSERT INTO switch_metadata VALUES ('kitchen', 'v1', 'v9', 'abcd0123', '2026-01-01T00:00:00Z')`,
		// no uuid -> cannot be attributed to a device, dropped
		`INSERT INTO switch_metadata VALUES ('porch', 'v1', 'v7', '', '2026-01-01T00:00:00Z')`,
		// a renamed device reported under two names -> most recent report wins
		`INSERT INTO switch_metadata VALUES ('old-name', 'v1', 'v4', 'FFFF', '2026-01-01T00:00:00Z')`,
		`INSERT INTO switch_metadata VALUES ('new-name', 'v2', 'v4', 'ffff', '2026-01-02T00:00:00Z')`,
	} {
		_, err := db.Exec(stmt)
		require.NoError(t, err, stmt)
	}

	require.NoError(t, db.Close())

	st, err := Open(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })

	var n int
	require.NoError(t, st.db.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'switch_metadata'`).Scan(&n))
	require.Zero(t, n, "switch_metadata should be dropped")

	require.NoError(t, st.db.QueryRow(`SELECT COUNT(*) FROM device_metadata`).Scan(&n))
	require.Equal(t, 2, n)

	md, err := st.GetSwitchMetadata(ctx, "ABCD0123")
	require.NoError(t, err)
	require.Equal(t, "kitchen", md.SwitchName)
	require.Equal(t, "v1", md.FirmwareVersion)
	require.Equal(t, "v9", md.Layout)

	md, err = st.GetSwitchMetadata(ctx, "FFFF")
	require.NoError(t, err)
	require.Equal(t, "new-name", md.SwitchName)
	require.Equal(t, "v2", md.FirmwareVersion)
}
