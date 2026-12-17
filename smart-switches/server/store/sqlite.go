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

func (s *SQLite) UpsertSwitchMetadata(ctx context.Context, md model.SwitchMetadata) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO device_metadata
		(device_uuid, switch_name, firmware_version, layout, last_seen)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (device_uuid) DO UPDATE SET
			switch_name      = excluded.switch_name,
			firmware_version = excluded.firmware_version,
			layout           = excluded.layout,
			last_seen        = excluded.last_seen`,
		md.DeviceUUID, md.SwitchName, md.FirmwareVersion, md.Layout,
		md.LastSeen.UTC().Format(time.RFC3339Nano))

	return err
}

func (s *SQLite) GetSwitchMetadata(ctx context.Context, deviceUUID string) (*model.SwitchMetadata, error) {
	md := model.SwitchMetadata{DeviceUUID: deviceUUID}

	var lastSeen string

	err := s.db.QueryRowContext(ctx,
		`SELECT switch_name, firmware_version, layout, last_seen FROM device_metadata WHERE device_uuid = ?`,
		deviceUUID).Scan(&md.SwitchName, &md.FirmwareVersion, &md.Layout, &lastSeen)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q", ErrMetadataNotFound, deviceUUID)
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

func (s *SQLite) UpsertDevice(ctx context.Context, d model.Device) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO devices
		(device_id, name, layout, version, ip, uptime_s, ota_capable, last_boot_reason,
		 mac, rssi, free_mem, micropython_version, last_seen)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (device_id) DO UPDATE SET
			name                = excluded.name,
			layout              = excluded.layout,
			version             = excluded.version,
			ip                  = excluded.ip,
			uptime_s            = excluded.uptime_s,
			ota_capable         = excluded.ota_capable,
			last_boot_reason    = excluded.last_boot_reason,
			mac                 = excluded.mac,
			rssi                = excluded.rssi,
			free_mem            = excluded.free_mem,
			micropython_version = excluded.micropython_version,
			last_seen           = excluded.last_seen`,
		d.DeviceID, d.Name, d.Layout, d.Version, d.IP, d.UptimeS, d.OTACapable, d.LastBootReason,
		d.MAC, d.RSSI, d.FreeMem, d.MicroPythonVersion,
		d.LastSeen.UTC().Format(time.RFC3339Nano))

	return err
}

const deviceColumns = `device_id, name, layout, version, ip, uptime_s, ota_capable, last_boot_reason,
	mac, rssi, free_mem, micropython_version, last_seen`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDevice(row rowScanner) (*model.Device, error) {
	var (
		d        model.Device
		mac      sql.NullString
		rssi     sql.NullInt64
		freeMem  sql.NullInt64
		mpy      sql.NullString
		lastSeen string
	)

	err := row.Scan(&d.DeviceID, &d.Name, &d.Layout, &d.Version, &d.IP, &d.UptimeS, &d.OTACapable,
		&d.LastBootReason, &mac, &rssi, &freeMem, &mpy, &lastSeen)
	if err != nil {
		return nil, err
	}

	d.MAC = nullStringPtr(mac)
	d.MicroPythonVersion = nullStringPtr(mpy)

	if rssi.Valid {
		v := int(rssi.Int64)
		d.RSSI = &v
	}

	if freeMem.Valid {
		v := freeMem.Int64
		d.FreeMem = &v
	}

	d.LastSeen, err = time.Parse(time.RFC3339Nano, lastSeen)
	if err != nil {
		return nil, fmt.Errorf("decode last_seen %q: %w", lastSeen, err)
	}

	return &d, nil
}

func (s *SQLite) GetDevice(ctx context.Context, deviceID string) (*model.Device, error) {
	d, err := scanDevice(s.db.QueryRowContext(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE device_id = ?`, deviceID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q", ErrDeviceNotFound, deviceID)
	}

	return d, err
}

func (s *SQLite) ListDevices(ctx context.Context) ([]model.Device, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+deviceColumns+` FROM devices ORDER BY device_id`)
	if err != nil {
		return nil, err
	}

	devices := []model.Device{}

	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}

		devices = append(devices, *d)
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	return devices, nil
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
