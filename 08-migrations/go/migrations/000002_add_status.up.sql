-- A SECOND migration shows how schema evolves over time. Adding a column with a
-- default is safe and backfills existing rows. migrate runs this only on databases
-- still at version 1.
ALTER TABLE vms ADD COLUMN status TEXT NOT NULL DEFAULT 'running';
