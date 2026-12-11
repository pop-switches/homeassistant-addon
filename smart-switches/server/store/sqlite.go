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

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/config"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

// SQLite is a Store backed by a single SQLite database file.
type SQLite struct {
	db *sql.DB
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

	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}

	return &SQLite{db: db}, nil
}

// UnmigratedLayouts lists the old switch layouts, as "<switch> (<layout>)",
// that migration 0004 could not copy into switches_v2 because no device uuid
// is known for them.
func (s *SQLite) UnmigratedLayouts(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.switch_name || ' (' || l.version || ')' AS name
		FROM layouts l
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

	rows, err := tx.QueryContext(ctx, `SELECT name FROM switches`)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}

		cfg.Switches[name] = model.Switch{Layouts: map[model.LayoutVersion]model.LayoutInstance{}}
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	rows, err = tx.QueryContext(ctx, `SELECT switch_name, version, flipped, area_id FROM layouts`)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var (
			name, version string
			flipped       bool
			areaID        sql.NullString
		)

		if err := rows.Scan(&name, &version, &flipped, &areaID); err != nil {
			rows.Close()
			return nil, err
		}

		cfg.Switches[name].Layouts[model.LayoutVersion(version)] = model.LayoutInstance{
			AreaID:  nullStringPtr(areaID),
			Version: model.LayoutVersion(version),
			Buttons: map[string]model.Command{},
			Flipped: flipped,
		}
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	rows, err = tx.QueryContext(ctx, `SELECT switch_name, layout_version, key, cmd, color FROM buttons`)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var (
			name, version, key, cmd string
			color                   sql.NullString
		)

		if err := rows.Scan(&name, &version, &key, &cmd, &color); err != nil {
			rows.Close()
			return nil, err
		}

		command, err := newCommand(cmd, color)
		if err != nil {
			rows.Close()
			return nil, err
		}

		cfg.Switches[name].Layouts[model.LayoutVersion(version)].Buttons[key] = command
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (s *SQLite) ReplaceConfig(ctx context.Context, cfg *config.Config) error {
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
	// Cascades remove layouts and buttons.
	if _, err := tx.ExecContext(ctx, `DELETE FROM switches`); err != nil {
		return err
	}

	for name, sw := range cfg.Switches {
		if _, err := tx.ExecContext(ctx, `INSERT INTO switches (name) VALUES (?)`, name); err != nil {
			return fmt.Errorf("insert switch %q: %w", name, err)
		}

		for version, layout := range sw.Layouts {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO layouts (switch_name, version, flipped, area_id) VALUES (?, ?, ?, ?)`,
				name, string(version), layout.Flipped, layout.AreaID,
			); err != nil {
				return fmt.Errorf("insert layout %q/%q: %w", name, version, err)
			}

			for key, cmd := range layout.Buttons {
				var color any

				if cmd.Color != nil {
					b, err := json.Marshal(cmd.Color)
					if err != nil {
						return err
					}

					color = string(b)
				}

				if _, err := tx.ExecContext(ctx,
					`INSERT INTO buttons (switch_name, layout_version, key, cmd, color) VALUES (?, ?, ?, ?, ?)`,
					name, string(version), key, cmd.Cmd, color,
				); err != nil {
					return fmt.Errorf("insert button %q/%q/%q: %w", name, version, key, err)
				}
			}
		}
	}

	return nil
}

func (s *SQLite) GetSwitchLayout(ctx context.Context, switchName string, version model.LayoutVersion) (*model.LayoutInstance, error) {
	layout, err := s.layout(ctx, switchName, version)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT key, cmd, color FROM buttons WHERE switch_name = ? AND layout_version = ?`,
		switchName, string(version))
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

		layout.Buttons[key] = command
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	return layout, nil
}

func (s *SQLite) GetCommand(ctx context.Context, switchName string, version model.LayoutVersion, key string) (*model.Command, error) {
	// Distinguish missing switch / layout / button for precise errors.
	if _, err := s.layout(ctx, switchName, version); err != nil {
		return nil, err
	}

	var (
		cmd   string
		color sql.NullString
	)

	err := s.db.QueryRowContext(ctx,
		`SELECT cmd, color FROM buttons WHERE switch_name = ? AND layout_version = ? AND key = ?`,
		switchName, string(version), key).Scan(&cmd, &color)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q for layout %q", ErrCommandNotFound, key, string(version))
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

// layout returns the layout with an empty button map.
func (s *SQLite) layout(ctx context.Context, switchName string, version model.LayoutVersion) (*model.LayoutInstance, error) {
	var exists bool

	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM switches WHERE name = ?)`, switchName).Scan(&exists)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, fmt.Errorf("%w: %q", ErrSwitchNotFound, switchName)
	}

	layout := &model.LayoutInstance{Version: version, Buttons: map[string]model.Command{}}

	var areaID sql.NullString

	err = s.db.QueryRowContext(ctx,
		`SELECT flipped, area_id FROM layouts WHERE switch_name = ? AND version = ?`,
		switchName, string(version)).Scan(&layout.Flipped, &areaID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q for switch %q", ErrLayoutNotFound, string(version), switchName)
	}

	if err != nil {
		return nil, err
	}

	layout.AreaID = nullStringPtr(areaID)

	return layout, nil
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
