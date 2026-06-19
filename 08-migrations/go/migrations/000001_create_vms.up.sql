-- golang-migrate: each migration is a PAIR of files, NN_<name>.up.sql / .down.sql.
-- `up` applies the change; `down` reverses it. migrate records the version in a
-- schema_migrations table so it only runs each step once.
CREATE SEQUENCE IF NOT EXISTS vm_id_seq START 3;

CREATE TABLE vms (
    id    TEXT PRIMARY KEY DEFAULT ('vm-' || nextval('vm_id_seq')),
    name  TEXT NOT NULL,
    vcpus INTEGER NOT NULL CHECK (vcpus >= 1)
);

INSERT INTO vms (id, name, vcpus) VALUES
    ('vm-1', 'web', 2),
    ('vm-2', 'db', 4)
ON CONFLICT DO NOTHING;
