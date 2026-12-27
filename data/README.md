# Data

## Current database storage

Maxi Knows uses PostgreSQL 18 for local development and production. PostgreSQL runs as a separate Docker Compose service and stores its data in the persistent `postgres_data` named volume, mounted at `/var/lib/postgresql` inside the database container.

The `data/` directory is no longer used as the runtime database location by the Go application. The application connects to PostgreSQL using `DATABASE_URL`.

The database configuration is defined in:

- [compose.postgres-dev.yaml](../compose.postgres-dev.yaml) for local development.
- [compose.yaml](../compose.yaml) for production.
- [001_initial_schema.sql](../go/migrations/001_initial_schema.sql) for the initial database schema.

The production Azure VM has been shut down following the completion of the project.

## Historical SQLite storage

Before the PostgreSQL migration, this directory contained the local SQLite database (`whoknows.db`). Database files were kept separate from source code and excluded from Git. The former production Docker Compose configuration mounted the directory into the application container to persist SQLite data.

SQLite database files may still exist in local working copies or backups, but they are no longer required to run the Go application. The [SQLite export script](../scripts/export-sqlite.py) and [PostgreSQL import script](../scripts/import-sqlite.sql) are retained for reference and migration purposes.

## Data handling

Do not commit database files, database dumps, exported CSV files, credentials or other sensitive runtime data to Git. Such files may contain personal information, password hashes and hashed session tokens.

A persistent Docker volume is not a substitute for a database backup. Removing the volume can delete the stored database data.

## Related documentation

- [PostgreSQL migration](../docs/postgresql-migration.md): database setup, migration and verification.
- [Backup and restore](../docs/backup-and-restore.md): backup procedures and recovery.
- [Project structure](../docs/project-structure.md): repository layout and directory responsibilities.
