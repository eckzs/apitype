-- Shared schema for every 02-persistence example (Go/Python/C#, raw and ORM).
-- Auto-applied by docker-compose on first boot (see ../docker-compose.yml).
--
-- This is the SAME `vms` data the in-memory examples (00-std/01-framework)
-- hard-coded in a map/dict — now it lives in a real table instead.

-- A sequence owns id generation. The in-memory examples used `vm-{len+1}`,
-- which is RACY under concurrency (two requests can compute the same id).
-- Letting the DB hand out ids via a sequence is the prod-level fix. Start at 3
-- so the two seed rows below keep their original vm-1 / vm-2 ids.
CREATE SEQUENCE IF NOT EXISTS vm_id_seq START 3;

CREATE TABLE IF NOT EXISTS vms (
    -- DB generates ids like 'vm-3', 'vm-4', ... on INSERT (no id from the app).
    -- Apps read it back with `RETURNING id` (raw) or after-insert refresh (ORM).
    id    TEXT PRIMARY KEY DEFAULT ('vm-' || nextval('vm_id_seq')),
    name  TEXT NOT NULL,
    -- CHECK mirrors the app-level validation (vcpus >= 1). Defense in depth:
    -- the DB refuses bad rows even if a bug slips past the API validation.
    vcpus INTEGER NOT NULL CHECK (vcpus >= 1)
);

-- Seed the same two rows every previous example started with.
-- ON CONFLICT DO NOTHING makes this idempotent (safe if it somehow re-runs).
INSERT INTO vms (id, name, vcpus) VALUES
    ('vm-1', 'web', 2),
    ('vm-2', 'db',  4)
ON CONFLICT (id) DO NOTHING;
