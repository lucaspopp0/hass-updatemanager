-- Per-entity update check configuration. No foreign key to any entity table:
-- entities live in Home Assistant.
CREATE TABLE update_configs (
    entity_id       TEXT NOT NULL PRIMARY KEY,
    refresh_cadence TEXT NOT NULL
);
