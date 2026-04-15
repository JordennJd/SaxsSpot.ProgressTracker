-- +migrate Up
ALTER TABLE progress_tracker.job
    ADD COLUMN IF NOT EXISTS is_irrelevant boolean NOT NULL DEFAULT false;
