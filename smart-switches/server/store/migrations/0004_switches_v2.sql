-- switches_v2 merges the old "switch" and "layout" concepts: one row per
-- physical device, keyed by its device uuid (uppercase hex, as sent by the
-- firmware). Names are unique.
--
-- The old switches / layouts / buttons tables are left untouched so the
-- migration can be rolled back; they are dropped in a later migration once
-- nothing reads them.
CREATE TABLE switches_v2 (
    uuid           TEXT    NOT NULL PRIMARY KEY CHECK (uuid <> '' AND uuid = upper(uuid)),
    name           TEXT    NOT NULL UNIQUE COLLATE NOCASE CHECK (name <> ''),
    layout_version TEXT    NOT NULL,
    flipped        INTEGER NOT NULL DEFAULT 0 CHECK (flipped IN (0, 1)),
    -- Home Assistant area the switch is assigned to; NULL when unassigned.
    area_id        TEXT
);

CREATE TABLE switches_v2_buttons (
    switch_uuid TEXT NOT NULL REFERENCES switches_v2 (uuid) ON DELETE CASCADE ON UPDATE CASCADE,
    key         TEXT NOT NULL,
    cmd         TEXT NOT NULL,
    -- JSON array of ints (e.g. [0,255,0]); NULL when no color is configured.
    color       TEXT,
    PRIMARY KEY (switch_uuid, key)
);

-- One switches_v2 row per old layout whose device is known: the latest
-- metadata report for the switch name must carry a uuid and the same layout.
-- Layouts without such a match are not copied (see logUnmigratedLayouts).
-- OR IGNORE: if two old names reported the same uuid, the first one wins and
-- the other is reported as unmigrated rather than failing the whole migration.
INSERT OR IGNORE INTO switches_v2 (uuid, name, layout_version, flipped, area_id)
SELECT upper(m.device_uuid),
       l.switch_name || ' (' || l.version || ')',
       l.version,
       l.flipped,
       l.area_id
FROM layouts l
JOIN switch_metadata m ON m.switch_name = l.switch_name
WHERE m.device_uuid <> ''
  AND m.layout = l.version;

INSERT INTO switches_v2_buttons (switch_uuid, key, cmd, color)
SELECT v.uuid, b.key, b.cmd, b.color
FROM buttons b
JOIN switches_v2 v ON v.name = b.switch_name || ' (' || b.layout_version || ')';
