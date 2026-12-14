-- Nothing reads or writes the old switch / layout / button tables since
-- switches_v2 took over (see 0004). Layouts that 0004 could not match to a device
-- uuid were not copied and are gone with these tables.
DROP TABLE buttons;
DROP TABLE layouts;
DROP TABLE switches;
