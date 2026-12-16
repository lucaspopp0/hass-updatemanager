-- Automatic installation: per-entity soak (min_age) and hold, plus the first
-- time each version was seen. See docs/update-delay-options.md.
ALTER TABLE update_configs ADD COLUMN min_age TEXT;                 -- NULL = use the default
ALTER TABLE update_configs ADD COLUMN hold    INTEGER NOT NULL DEFAULT 0;

-- No foreign key: entities live in Home Assistant.
CREATE TABLE updateable_versions (
    entity_id     TEXT NOT NULL,
    version       TEXT NOT NULL,
    first_seen_at TEXT NOT NULL,   -- UTC RFC 3339
    PRIMARY KEY (entity_id, version)
);
