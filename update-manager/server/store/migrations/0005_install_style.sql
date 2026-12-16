-- Per-entity install style replaces the hold switch. NULL = use the default
-- (settings key default_install_style). A hold becomes the "manual" style.
ALTER TABLE update_configs ADD COLUMN install_style TEXT;
UPDATE update_configs SET install_style = 'manual' WHERE hold = 1;
ALTER TABLE update_configs DROP COLUMN hold;
