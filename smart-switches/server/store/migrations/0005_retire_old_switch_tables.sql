-- Nothing reads or writes the old switch / layout / button tables since
-- switches_v2 took over (see 0004). Rename them rather than drop them: an install
-- that jumps straight from before 0004 to here would otherwise lose any layout 0004
-- could not match to a device uuid before its startup log can be read. The legacy_*
-- tables are dropped by a later migration.
ALTER TABLE buttons  RENAME TO legacy_buttons;
ALTER TABLE layouts  RENAME TO legacy_layouts;
ALTER TABLE switches RENAME TO legacy_switches;
