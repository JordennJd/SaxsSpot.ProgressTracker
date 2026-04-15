-- +migrate Down
ALTER TABLE progress_tracker.job DROP COLUMN IF EXISTS is_irrelevant;
