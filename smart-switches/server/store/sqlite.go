package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite" // pure-Go driver, registers as "sqlite"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

// SQLite is a Store backed by a single SQLite database file.
type SQLite struct {
	db *sql.DB

	// applied is the versions of the migrations that Open just applied.
	applied []int
}

var _ Store = (*SQLite)(nil)

// Open opens (creating if needed) the database at path and applies any pending
// migrations.
func Open(ctx context.Context, path string) (*SQLite, error) {
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(1)")
	// Take the write lock when a transaction starts, so concurrent writers
	// queue on busy_timeout instead of failing on a read-to-write upgrade.
	q.Set("_txlock", "immediate")

	dsn := (&url.URL{Scheme: "file", Opaque: path, RawQuery: q.Encode()}).String()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %q: %w", path, err)
	}

	applied, err := migrate(ctx, db)
	if err != nil {
		db.Close()
		return nil, err
	}

	return &SQLite{db: db, applied: applied}, nil
}

// AppliedMigrations returns the versions of the migrations that Open applied,
// in order; empty when the database was already up to date.
func (s *SQLite) AppliedMigrations() []int {
	return s.applied
}

// UnmigratedLayouts lists the old switch layouts (now the legacy_layouts table),
// as "<switch> (<layout>)", that migration 0004 could not copy into switches_v2 because no device uuid
// is known for them.
func (s *SQLite) UnmigratedLayouts(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.switch_name || ' (' || l.version || ')' AS name
		FROM legacy_layouts l
		WHERE NOT EXISTS (SELECT 1 FROM switches_v2 v WHERE v.name = l.switch_name || ' (' || l.version || ')')
		ORDER BY name`)
	if err != nil {
		return nil, err
	}

	var names []string

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}

		names = append(names, name)
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	return names, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) GetConfig(ctx context.Context) (*config.Config, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	cfg := config.NewDefaultConfig()

	rows, err := tx.QueryContext(ctx, `SELECT uuid, name, layout_version, flipped, area_id FROM switches_v2`)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var (
			sw     model.SwitchV2
			areaID sql.NullString
		)

		if err := rows.Scan(&sw.UUID, &sw.Name, &sw.LayoutVersion, &sw.Flipped, &areaID); err != nil {
			rows.Close()
			return nil, err
		}

		sw.AreaID = nullStringPtr(areaID)
		sw.Buttons = map[string]model.Command{}
		cfg.SwitchesV2[sw.UUID] = sw
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	rows, err = tx.QueryContext(ctx, `SELECT switch_uuid, key, cmd, color FROM switches_v2_buttons`)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var (
			uuid, key, cmd string
			color          sql.NullString
		)

		if err := rows.Scan(&uuid, &key, &cmd, &color); err != nil {
			rows.Close()
			return nil, err
		}

		command, err := newCommand(cmd, color)
		if err != nil {
			rows.Close()
			return nil, err
		}

		cfg.SwitchesV2[uuid].Buttons[key] = command
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (s *SQLite) ReplaceConfig(ctx context.Context, cfg *config.Config) error {
	if err := cfg.Normalize(); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if err := replaceConfig(ctx, tx, cfg); err != nil {
		return err
	}

	return tx.Commit()
}

func replaceConfig(ctx context.Context, tx *sql.Tx, cfg *config.Config) error {
	// Cascades remove buttons.
	if _, err := tx.ExecContext(ctx, `DELETE FROM switches_v2`); err != nil {
		return err
	}

	for uuid, sw := range cfg.SwitchesV2 {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO switches_v2 (uuid, name, layout_version, flipped, area_id) VALUES (?, ?, ?, ?, ?)`,
			uuid, sw.Name, string(sw.LayoutVersion), sw.Flipped, sw.AreaID,
		); err != nil {
			return fmt.Errorf("insert switch %q: %w", uuid, err)
		}

		for key, cmd := range sw.Buttons {
			var color any

			if cmd.Color != nil {
				b, err := json.Marshal(cmd.Color)
				if err != nil {
					return err
				}

				color = string(b)
			}

			if _, err := tx.ExecContext(ctx,
				`INSERT INTO switches_v2_buttons (switch_uuid, key, cmd, color) VALUES (?, ?, ?, ?)`,
				uuid, key, cmd.Cmd, color,
			); err != nil {
				return fmt.Errorf("insert button %q/%q: %w", uuid, key, err)
			}
		}
	}

	return nil
}

func (s *SQLite) GetSwitch(ctx context.Context, uuid string) (*model.SwitchV2, error) {
	uuid = config.NormalizeUUID(uuid)
	sw := &model.SwitchV2{UUID: uuid, Buttons: map[string]model.Command{}}

	var areaID sql.NullString

	err := s.db.QueryRowContext(ctx,
		`SELECT name, layout_version, flipped, area_id FROM switches_v2 WHERE uuid = ?`,
		uuid).Scan(&sw.Name, &sw.LayoutVersion, &sw.Flipped, &areaID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: uuid %q", ErrSwitchNotFound, uuid)
	}

	if err != nil {
		return nil, err
	}

	sw.AreaID = nullStringPtr(areaID)

	rows, err := s.db.QueryContext(ctx,
		`SELECT key, cmd, color FROM switches_v2_buttons WHERE switch_uuid = ?`, uuid)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var (
			key, cmd string
			color    sql.NullString
		)

		if err := rows.Scan(&key, &cmd, &color); err != nil {
			rows.Close()
			return nil, err
		}

		command, err := newCommand(cmd, color)
		if err != nil {
			rows.Close()
			return nil, err
		}

		sw.Buttons[key] = command
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	return sw, nil
}

func (s *SQLite) GetCommandByUUID(ctx context.Context, uuid, key string) (*model.Command, error) {
	uuid = config.NormalizeUUID(uuid)

	var exists bool

	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM switches_v2 WHERE uuid = ?)`, uuid).Scan(&exists)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, fmt.Errorf("%w: uuid %q", ErrSwitchNotFound, uuid)
	}

	var (
		cmd   string
		color sql.NullString
	)

	err = s.db.QueryRowContext(ctx,
		`SELECT cmd, color FROM switches_v2_buttons WHERE switch_uuid = ? AND key = ?`,
		uuid, key).Scan(&cmd, &color)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q for switch %q", ErrCommandNotFound, key, uuid)
	}

	if err != nil {
		return nil, err
	}

	command, err := newCommand(cmd, color)
	if err != nil {
		return nil, err
	}

	return &command, nil
}

func (s *SQLite) GetCommandByName(ctx context.Context, switchName string, version model.LayoutVersion, key string) (*model.Command, error) {
	var uuid string

	// Migrated switches are named "<switch> (<layout>)"; the column compares
	// case-insensitively.
	name := fmt.Sprintf("%s (%s)", switchName, string(version))

	err := s.db.QueryRowContext(ctx, `SELECT uuid FROM switches_v2 WHERE name = ?`, name).Scan(&uuid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q", ErrSwitchNotFound, name)
	}

	if err != nil {
		return nil, err
	}

	return s.GetCommandByUUID(ctx, uuid, key)
}

func (s *SQLite) UpsertSwitchMetadata(ctx context.Context, md model.SwitchMetadata) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO switch_metadata
		(switch_name, firmware_version, layout, device_uuid, last_seen)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (switch_name) DO UPDATE SET
			firmware_version = excluded.firmware_version,
			layout           = excluded.layout,
			device_uuid      = excluded.device_uuid,
			last_seen        = excluded.last_seen`,
		md.SwitchName, md.FirmwareVersion, md.Layout, md.DeviceUUID,
		md.LastSeen.UTC().Format(time.RFC3339Nano))

	return err
}

func (s *SQLite) GetSwitchMetadata(ctx context.Context, switchName string) (*model.SwitchMetadata, error) {
	md := model.SwitchMetadata{SwitchName: switchName}

	var lastSeen string

	err := s.db.QueryRowContext(ctx,
		`SELECT firmware_version, layout, device_uuid, last_seen FROM switch_metadata WHERE switch_name = ?`,
		switchName).Scan(&md.FirmwareVersion, &md.Layout, &md.DeviceUUID, &lastSeen)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q", ErrMetadataNotFound, switchName)
	}

	if err != nil {
		return nil, err
	}

	md.LastSeen, err = time.Parse(time.RFC3339Nano, lastSeen)
	if err != nil {
		return nil, fmt.Errorf("decode last_seen %q: %w", lastSeen, err)
	}

	return &md, nil
}

func nullStringPtr(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}

	return &s.String
}

func newCommand(cmd string, color sql.NullString) (model.Command, error) {
	c := model.Command{Cmd: cmd}

	if color.Valid {
		if err := json.Unmarshal([]byte(color.String), &c.Color); err != nil {
			return model.Command{}, fmt.Errorf("decode color %q: %w", color.String, err)
		}
	}

	return c, nil
}

func closeRows(rows *sql.Rows) error {
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}

	return rows.Close()
}
