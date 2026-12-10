# PostgreSQL Migration

Completed: 10 December 2026

Maxi Knows was migrated from SQLite to PostgreSQL 18. The Go application now uses PostgreSQL in both local development and production. The migration preserved existing users, pages and sessions.

## Database choice

PostgreSQL was chosen to support concurrent database access and provide a client-server database with dedicated user roles, access control and backup tools. It also integrates with our existing Docker and CI/CD setup.

The application continues to use Go's `database/sql` package with the pgx driver and raw SQL. No ORM was introduced. Schema changes are managed through version-controlled SQL files rather than an automated migration framework.

## Architecture

In production, PostgreSQL runs as a separate Docker Compose service on the same VM as the Go application. The application connects to the `db` service through the internal Docker network. PostgreSQL does not publish its port to the host.

| Component | Purpose |
| --- | --- |
| `maxiknows` | Application database |
| `maxiknows_admin` | Database administration, schema changes, migration and backups |
| `maxiknows_app` | Restricted database user for the Go application |
| `postgres_data` | Persistent Docker volume for PostgreSQL data |

The application user can read pages, create and update users, manage sessions and use the user ID sequence. It does not own the database tables and is not a database administrator.

The database currently shares the VM with the application and monitoring services. This keeps the infrastructure simple, but does not provide independent database hosting or high availability.

## Local development

Run the following commands from the repository root in PowerShell with Docker running.

Create a local `.env.postgres` file containing development-only credentials:

```dotenv
POSTGRES_DB=maxiknows
POSTGRES_USER=maxiknows
POSTGRES_PASSWORD=devpassword
```

This file is ignored by Git. Never use these example credentials in production.

Start PostgreSQL:

```powershell
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml up -d db
```

Check that the database container is healthy:

```powershell
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml ps
```

On a newly initialized, empty database, apply the schema:

```powershell
Get-Content -Raw .\go\migrations\001_initial_schema.sql | docker compose --env-file .env.postgres -f compose.postgres-dev.yaml exec -T db psql -U maxiknows -d maxiknows -v ON_ERROR_STOP=1 --single-transaction -f -
```

Do not run the initial schema again on an existing database. The application does not create its tables automatically.

Start the Go application with Docker Compose:

```powershell
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml up -d --build
```

The application is available at `http://localhost:8080`. PostgreSQL is available locally at `127.0.0.1:5433`.

Alternatively, run the Go application directly while the PostgreSQL container is running:

```powershell
cd go
$env:DATABASE_URL = "postgresql://maxiknows:devpassword@localhost:5433/maxiknows?sslmode=disable"
go run ./cmd/maxi-knows
```

Use the separate `maxiknows_test` database with the same schema and set `TEST_DATABASE_URL` when running the storage tests locally. Tests must not run against production data.

## Schema and migration files

| File | Purpose |
| --- | --- |
| `go/migrations/001_initial_schema.sql` | Creates the PostgreSQL schema |
| `scripts/export-sqlite.py` | Exports SQLite data to CSV and calculates the next user ID |
| `scripts/import-sqlite.sql` | Imports the CSV files and sets the PostgreSQL identity sequence |
| `compose.postgres-dev.yaml` | Local PostgreSQL and application setup |
| `compose.yaml` | Production Docker Compose configuration |
| `.env.example` | Example production environment variables |

The schema consists of three tables:

- `users`: user IDs, usernames, email addresses, password hashes and password reset status.
- `pages`: titles, URLs, language, last updated timestamps and page content.
- `sessions`: hashed session tokens, user IDs and expiration timestamps.

User IDs and existing password hashes were preserved. The SQLite integer password reset flag was converted to a PostgreSQL boolean. A foreign key was added from `sessions.user_id` to `users.id`. SQL queries were adapted to PostgreSQL, including numbered parameters and `RETURNING` for generated IDs.

Future schema changes should be added as new, numbered SQL migration files, reviewed through pull requests and tested before being applied to production. There is currently no automated migration runner or migration history table. Schema changes must be applied explicitly in the correct order.

## Production migration

The migration was rehearsed locally using a separate PostgreSQL database before touching production data.

1. Preserve the existing SQLite application image and Compose configuration for rollback.
2. Verify the existing backups and inspect the production SQLite database.
3. Prepare PostgreSQL, create the schema and configure the restricted application user while the SQLite application remains online.
4. Stop the SQLite application to prevent further writes.
5. Create and verify a final SQLite backup using SQLite's `.backup` command.
6. Export users, pages and sessions from the backup using `scripts/export-sqlite.py`.
7. Transfer the CSV files to the PostgreSQL container and restrict their file permissions.
8. Execute `scripts/import-sqlite.sql` with `ON_ERROR_STOP=1`, `--single-transaction` and the next user ID calculated during export.
9. Compare all migrated rows and column values against the final SQLite backup and verify the identity sequence.
10. Create `.postgres-migration-ready`, merge the approved migration changes and allow CI/CD to deploy the PostgreSQL version of the application.

### Migration result

| Table | SQLite rows | PostgreSQL rows |
| --- | ---: | ---: |
| `users` | 6,360 | 6,360 |
| `pages` | 51 | 51 |
| `sessions` | 4,882 | 4,882 |

All migrated row contents matched the SQLite backup after the expected type conversions. No data loss was detected. The next user ID was set to 6364.

The application was stopped during the final backup, migration, verification and automated deployment to avoid losing writes during the transition. After deployment, PostgreSQL connections and a new user record were verified in production.

## CI/CD and production configuration

The existing GitHub Actions workflows were adapted to run Go tests, Docker smoke tests and Playwright tests against PostgreSQL. CI uses separate test databases and test data rather than production data.

After a successful merge to `main`, Go CI builds and publishes the application image to GHCR. The deployment workflow transfers the production configuration to the VM and starts the services using Docker Compose.

Production requires the following environment variables:

| Variable | Purpose |
| --- | --- |
| `POSTGRES_PASSWORD` | PostgreSQL administrator password |
| `DATABASE_URL` | Application connection URL using `maxiknows_app` |
| `GRAFANA_ADMIN_PASSWORD` | Grafana administrator password |

The database credentials are stored in `.env.production` on the VM. Grafana credentials are stored separately in `.env.grafana`. Neither file should be committed or shared publicly. The production database connection uses the internal Docker network.

The deployment workflow checks that `.env.production` and `.postgres-migration-ready` exist before deploying. The marker was created after the one-time data migration was verified; it does not itself run or validate migrations. Future schema changes still require explicit coordination before deployment.

## Backup and restore

PostgreSQL backups use `pg_dump` in custom archive format (`-Fc`). Backups can be created while the application is running.

On the VM, create a new backup in a private directory:

```bash
(
    umask 077
    set -o noclobber
    sudo docker exec maxi-knows-db-1 pg_dump \
        -U maxiknows_admin -d maxiknows -Fc \
        > /home/azureuser/backups/maxiknows-$(date -u +%F_%H%M%S).dump
)
```

Check that `pg_dump` succeeds before using the resulting file. A failed command may leave an incomplete archive.

Inspect an archive with `pg_restore --list`. To test a restore, create a separate empty database, restrict access to it and restore the archive into that database. The following example uses the first production backup and assumes the restore-test database does not already exist:

```bash
sudo docker exec maxi-knows-db-1 createdb -U maxiknows_admin maxiknows_restore_test

sudo docker exec maxi-knows-db-1 psql -U maxiknows_admin -d postgres \
    -v ON_ERROR_STOP=1 \
    -c 'REVOKE CONNECT ON DATABASE maxiknows_restore_test FROM PUBLIC;'

sudo docker exec -i maxi-knows-db-1 pg_restore \
    -U maxiknows_admin -d maxiknows_restore_test \
    --exit-on-error --single-transaction \
    < /home/azureuser/backups/postgres-migration-2026-12-10/maxiknows-first.dump
```

After a successful restore, verify the restored data and remove only the temporary restore-test database. Never restore over the active production database as a test.

The first production backup was successfully restored into a separate database. Both the final SQLite backup and the first PostgreSQL backup were also copied to a local computer outside the repository and verified using SHA-256 checksums.

Backups contain sensitive data and must be kept private. The PostgreSQL dump includes the application schema, data and object permissions, but not the database server's global roles and their credentials. These must be recreated or recovered separately when restoring to a new server.

Automatic backups are not configured. The existing external copies are point-in-time backups, not continuously updated copies of the live database.

## Rollback

The original SQLite database, final SQLite backup, previous Compose configuration and previous Docker image (`maxi-knows:sqlite-rollback`) were retained during the migration.

Before the PostgreSQL application accepts new writes, a rollback can return to the previous SQLite version using the preserved configuration and image, with automated deployments paused. Once PostgreSQL has accepted new writes, reverting to the old SQLite database would lose subsequent changes unless those changes are recovered or migrated back first.

A full production rollback has not been rehearsed. The preserved resources provide a recovery option, not an automatic rollback mechanism.
