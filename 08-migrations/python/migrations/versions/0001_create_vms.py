"""create vms

Each migration is ONE file with upgrade()/downgrade(). `down_revision = None`
marks this as the first migration. The next one will set down_revision to '0001',
forming a linked list Alembic walks to know what to apply.

Revision ID: 0001
Revises:
"""
from alembic import op

revision = "0001"
down_revision = None
branch_labels = None
depends_on = None


def upgrade() -> None:
    # We use op.execute for raw SQL to match the schema used elsewhere in the course
    # (sequence-based ids). op.create_table() is the typed alternative.
    op.execute("CREATE SEQUENCE IF NOT EXISTS vm_id_seq START 3")
    op.execute(
        """
        CREATE TABLE vms (
            id    TEXT PRIMARY KEY DEFAULT ('vm-' || nextval('vm_id_seq')),
            name  TEXT NOT NULL,
            vcpus INTEGER NOT NULL CHECK (vcpus >= 1)
        )
        """
    )
    op.execute(
        """
        INSERT INTO vms (id, name, vcpus) VALUES
            ('vm-1', 'web', 2),
            ('vm-2', 'db', 4)
        ON CONFLICT DO NOTHING
        """
    )


def downgrade() -> None:
    op.execute("DROP TABLE IF EXISTS vms")
    op.execute("DROP SEQUENCE IF EXISTS vm_id_seq")
