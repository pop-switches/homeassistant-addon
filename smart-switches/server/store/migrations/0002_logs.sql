-- Log lines reported by switch firmware. Deliberately not a foreign key to
-- switches: logs are accepted from switches that haven't been configured yet,
-- and they should survive the config being replaced.
CREATE TABLE logs (
    -- Insertion order, which is what "oldest first" and trimming go by.
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    switch_name TEXT    NOT NULL,
    seq         INTEGER NOT NULL,
    uptime_ms   INTEGER NOT NULL,
    level       TEXT    NOT NULL,
    message     TEXT    NOT NULL,
    -- Estimated wall-clock time, RFC 3339 in UTC.
    logged_at   TEXT    NOT NULL,
    -- Devices resend entries they haven't had acknowledged. Matching the whole
    -- entry rather than seq alone means a device that loses its log file and
    -- restarts seq at 1 isn't silently dropped.
    UNIQUE (switch_name, seq, uptime_ms, level, message)
);
