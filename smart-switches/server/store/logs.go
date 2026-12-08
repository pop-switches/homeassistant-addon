package store

import (
	"context"
	"time"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

// MaxLogEntries is how many log entries are kept per switch.
const MaxLogEntries = 500

const logTimeFormat = time.RFC3339Nano

func (s *SQLite) AppendLogs(ctx context.Context, switchName string, entries []model.LogEntry) (int, error) {
	if len(entries) == 0 {
		return 0, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO logs (switch_name, seq, uptime_ms, level, message, logged_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT DO NOTHING`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	accepted := 0

	for _, e := range entries {
		res, err := stmt.ExecContext(ctx,
			switchName, e.Seq, e.UptimeMs, e.Level, e.Message, e.Time.UTC().Format(logTimeFormat))
		if err != nil {
			return 0, err
		}

		n, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}

		accepted += int(n)
	}

	if accepted > 0 {
		// Keep only the newest entries.
		_, err = tx.ExecContext(ctx,
			`DELETE FROM logs
			 WHERE switch_name = ?
			   AND id NOT IN (SELECT id FROM logs WHERE switch_name = ? ORDER BY id DESC LIMIT ?)`,
			switchName, switchName, MaxLogEntries)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return accepted, nil
}

func (s *SQLite) ListLogs(ctx context.Context, switchName string) ([]model.LogEntry, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT seq, uptime_ms, level, message, logged_at FROM logs WHERE switch_name = ? ORDER BY id`,
		switchName)
	if err != nil {
		return nil, err
	}

	entries := []model.LogEntry{}

	for rows.Next() {
		var (
			e        model.LogEntry
			loggedAt string
		)

		if err := rows.Scan(&e.Seq, &e.UptimeMs, &e.Level, &e.Message, &loggedAt); err != nil {
			rows.Close()
			return nil, err
		}

		if e.Time, err = time.Parse(logTimeFormat, loggedAt); err != nil {
			rows.Close()
			return nil, err
		}

		entries = append(entries, e)
	}

	if err := closeRows(rows); err != nil {
		return nil, err
	}

	return entries, nil
}
