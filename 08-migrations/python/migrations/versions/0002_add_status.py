"""add status column

down_revision = '0001' links this migration AFTER the first one. `alembic upgrade
head` applies 0001 then 0002; `alembic downgrade -1` reverses just this one.

Revision ID: 0002
Revises: 0001
"""
from alembic import op

revision = "0002"
down_revision = "0001"
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.execute("ALTER TABLE vms ADD COLUMN status TEXT NOT NULL DEFAULT 'running'")


def downgrade() -> None:
    op.execute("ALTER TABLE vms DROP COLUMN status")
