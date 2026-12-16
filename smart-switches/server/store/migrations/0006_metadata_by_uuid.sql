-- Key switch metadata by device uuid instead of switch name (see ARCH-002).
-- Names are user-chosen and can differ from what the switch reports, so lookups
-- by name missed switches that were configured under another name.
--
-- Reports are copied from switch_metadata only when they carry a device_uuid;
-- rows without one cannot be attributed to a device and are dropped (the
-- switch re-reports within a minute). If several names reported the same
-- uuid (a renamed device), the most recent report wins.
CREATE TABLE device_metadata (
    device_uuid      TEXT NOT NULL PRIMARY KEY,
    -- The name the switch reported; informational only, not a lookup key.
    switch_name      TEXT NOT NULL DEFAULT '',
    firmware_version TEXT NOT NULL,
    layout           TEXT NOT NULL DEFAULT '',
    -- UTC, RFC 3339; stamped by the server because the switch has no RTC.
    last_seen        TEXT NOT NULL
);

INSERT INTO device_metadata (device_uuid, switch_name, firmware_version, layout, last_seen)
SELECT UPPER(m.device_uuid), m.switch_name, m.firmware_version, m.layout, m.last_seen
FROM switch_metadata m
WHERE m.device_uuid != ''
  AND NOT EXISTS (
    SELECT 1 FROM switch_metadata o
    WHERE UPPER(o.device_uuid) = UPPER(m.device_uuid)
      AND (o.last_seen > m.last_seen
           OR (o.last_seen = m.last_seen AND o.switch_name > m.switch_name))
  );

DROP TABLE switch_metadata;
