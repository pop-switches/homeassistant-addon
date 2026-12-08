CREATE TABLE switches (
    name TEXT NOT NULL PRIMARY KEY
);

CREATE TABLE layouts (
    switch_name TEXT    NOT NULL REFERENCES switches (name) ON DELETE CASCADE,
    version     TEXT    NOT NULL,
    flipped     INTEGER NOT NULL DEFAULT 0 CHECK (flipped IN (0, 1)),
    PRIMARY KEY (switch_name, version)
);

CREATE TABLE buttons (
    switch_name    TEXT NOT NULL,
    layout_version TEXT NOT NULL,
    key            TEXT NOT NULL,
    cmd            TEXT NOT NULL,
    -- JSON array of ints (e.g. [0,255,0]); NULL when no color is configured.
    color          TEXT,
    PRIMARY KEY (switch_name, layout_version, key),
    FOREIGN KEY (switch_name, layout_version)
        REFERENCES layouts (switch_name, version) ON DELETE CASCADE
);
