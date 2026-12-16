-- Check state per entity, kept apart from update_configs because most entities
-- have no config. No foreign key: entities live in Home Assistant.
CREATE TABLE update_checks (
    entity_id       TEXT NOT NULL PRIMARY KEY,
    last_checked_at TEXT NOT NULL,   -- UTC RFC 3339; when a check was last requested
    last_error      TEXT,            -- NULL after a success
    failure_count   INTEGER NOT NULL DEFAULT 0
);
