-- Devices as reported by their heartbeats (ARCH-005). Kept apart from the
-- switch config and from device_metadata (ARCH-002): a device need not be
-- configured as a switch, and heartbeats carry what OTA updates need.
CREATE TABLE devices (
    -- Uppercase hex of machine.unique_id(); same value as switches_v2.uuid.
    device_id            TEXT NOT NULL PRIMARY KEY,
    name                 TEXT NOT NULL DEFAULT '',
    layout               TEXT NOT NULL DEFAULT '',
    version              TEXT NOT NULL DEFAULT '',
    ip                   TEXT NOT NULL DEFAULT '',
    uptime_s             INTEGER NOT NULL DEFAULT 0,
    ota_capable          INTEGER NOT NULL DEFAULT 0,
    last_boot_reason     TEXT NOT NULL DEFAULT '',
    mac                  TEXT,
    rssi                 INTEGER,
    free_mem             INTEGER,
    micropython_version  TEXT,
    -- UTC, RFC 3339; stamped by the server because the device has no RTC.
    last_seen            TEXT NOT NULL
);
