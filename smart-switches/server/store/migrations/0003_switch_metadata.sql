-- Latest metadata report per switch (see ARCH-002).
--
-- Deliberately has no foreign key to switches: ReplaceConfig runs
-- DELETE FROM switches on every config save, which would otherwise wipe this
-- table, and a switch may report before it has been configured.
CREATE TABLE switch_metadata (
    switch_name      TEXT NOT NULL PRIMARY KEY,
    firmware_version TEXT NOT NULL,
    layout           TEXT NOT NULL DEFAULT '',
    device_uuid      TEXT NOT NULL DEFAULT '',
    -- UTC, RFC 3339; stamped by the server because the switch has no RTC.
    last_seen        TEXT NOT NULL
);
