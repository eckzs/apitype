# Alembic runtime entry point. Alembic calls run_migrations_online() for `upgrade`/
# `downgrade`. We read the DB URL from the environment (12-factor) instead of from
# alembic.ini, so the same migrations run unchanged across dev/staging/prod.
import os
from logging.config import fileConfig

from alembic import context
from sqlalchemy import engine_from_config, pool

config = context.config

# Inject the DB URL from the env into the config Alembic hands to SQLAlchemy.
config.set_main_option("sqlalchemy.url", os.environ["DATABASE_URL"])

if config.config_file_name is not None:
    fileConfig(config.config_file_name)

# We write raw-SQL migrations by hand, so there is no ORM metadata to autogenerate
# from. target_metadata stays None.
target_metadata = None


def run_migrations_online() -> None:
    connectable = engine_from_config(
        config.get_section(config.config_ini_section, {}),
        prefix="sqlalchemy.",
        poolclass=pool.NullPool,
    )
    with connectable.connect() as connection:
        context.configure(connection=connection, target_metadata=target_metadata)
        with context.begin_transaction():
            context.run_migrations()


run_migrations_online()
