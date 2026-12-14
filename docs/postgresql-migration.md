# PostgreSQL Migration

Maxi Knows was migrated from SQLite to PostgreSQL 18. PostgreSQL is the database used by the final Go implementation in local development, CI and production. The production migration preserved existing users, pages and sessions. The Azure VM was shut down after the development phase; the production sections below describe the last deployed configuration and completed migration, not a currently running service.

## Database choice

PostgreSQL was chosen to support concurrent database access and provide a client-server database with dedicated user roles, access control and backup tools. It also integrates with the existing Docker and CI/CD setup.

The application continues to use Go's `database/sql` package with the pgx driver and raw SQL. No ORM was introduced. Schema changes are managed through version-controlled SQL files rather than an automated migration framework.

### Historical SQLite implementation

Before the migration, the Go application used a local SQLite database file (`data/whoknows.db`). In the containerized deployment, the database was stored outside the application container through a bind mount. The database path was configurable through `DB_PATH`. SQLite backups used the `.backup` command and were checked with `PRAGMA integrity_check`.

The development log records concurrent-write failures during parallel Playwright tests. The SQLite implementation was adjusted to use WAL mode, a 5-second busy timeout and a maximum of one open database connection. These settings belong to the previous implementation and are not required by the PostgreSQL application. See [Playwright E2E testing](playwright-e2e-testing.md) and [Database indexing](database-indexing.md) for related investigations.

## Architecture

In the final production configuration, PostgreSQL runs as a separate Docker Compose service on the same VM as the Go application. The application connects to the `db` service through the internal Docker network. PostgreSQL does not publish its port to the host in [compose.yaml](../compose.yaml).

| Component | Purpose |
| --- | --- |
| `maxiknows` | Application database |
| `maxiknows_admin` | Database administration, schema changes, migration and backups |
| `maxiknows_app` | Restricted database user for the Go application |
| `postgres_data` | Persistent Docker volume for PostgreSQL data |

According to the migration records, the application user can read pages, create and update users, manage sessions and use the user ID sequence. It does not own the database tables and is not a database administrator. The production role grants were configured on the VM and are not defined in the version-controlled schema or Compose file.

The database shares the VM with the application and monitoring services. This keeps the infrastructure simple, but does not provide independent database hosting or high availability. See [System architecture](system-architecture.md).

## Local development

Run the following commands from the repository root in PowerShell with Docker running.

Create a local `.env.postgres` file containing development-only credentials:

```dotenv
POSTGRES_DB=maxiknows
POSTGRES_USER=maxiknows
POSTGRES_PASSWORD=REPLACE_WITH_LOCAL_PASSWORD
```

Replace the placeholder with a local development password. Use a URL-safe password for this example, since Compose interpolates it directly into a connection URL. The file is intended to remain outside Git. Never reuse production credentials for local development.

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

Do not run the initial schema again on an existing database. The application checks its database connection on startup but does not create its tables automatically.

Start the Go application with Docker Compose:

```powershell
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml up -d --build
```

The application is available at `http://localhost:8080`. PostgreSQL is available locally on port `5433`. Both published ports are bound to the loopback interface in [compose.postgres-dev.yaml](../compose.postgres-dev.yaml).

Alternatively, run the Go application directly while the PostgreSQL container is running. Replace the password placeholder with the same local password used in `.env.postgres` (URI-encode it if necessary):

```powershell
cd go
$env:DATABASE_URL = "postgresql://maxiknows:REPLACE_WITH_LOCAL_PASSWORD@localhost:5433/maxiknows?sslmode=disable"
go run ./cmd/maxi-knows
```

For storage tests, create a separate empty `maxiknows_test` database, apply the same schema and set `TEST_DATABASE_URL` to its connection URL. Run `go test ./...` from `go/`. The [storage tests](../go/internal/storage/users_test.go) check the database name and truncate `sessions` and `users` with `RESTART IDENTITY` before each test. Never point them at production data, even if a database has the expected test name.

## Schema and migration files

| File | Purpose |
| --- | --- |
| [go/migrations/001_initial_schema.sql](../go/migrations/001_initial_schema.sql) | Creates the PostgreSQL schema |
| [scripts/export-sqlite.py](../scripts/export-sqlite.py) | Exports SQLite data to CSV and calculates the next user ID |
| [scripts/import-sqlite.sql](../scripts/import-sqlite.sql) | Imports the CSV files and sets the PostgreSQL identity sequence |
| [compose.postgres-dev.yaml](../compose.postgres-dev.yaml) | Local PostgreSQL and application setup |
| [compose.yaml](../compose.yaml) | Production Docker Compose configuration |
| [.env.example](../.env.example) | Example production environment variables |

The schema consists of three tables:

- `users`: user IDs (`BIGINT GENERATED BY DEFAULT AS IDENTITY`), unique usernames and email addresses, password hashes and a boolean password reset flag.
- `pages`: titles, unique URLs, language (`en` or `da`), nullable last-updated timestamps and page content.
- `sessions`: hashed session tokens, user IDs and expiration timestamps stored as Unix seconds in a `BIGINT` column.

User IDs and existing password hashes were preserved. The SQLite integer password reset flag was converted to a PostgreSQL boolean. The PostgreSQL schema enforces a foreign key from `sessions.user_id` to `users.id`.

The Go application was adapted to use PostgreSQL numbered parameters (`$1`, `$2`, etc.), `ILIKE` for case-insensitive content searches, PostgreSQL unique-constraint error handling and `RETURNING` in the existing ID-returning query helper. Obsolete SQLite initialization code and dependencies were removed from the Go application. See [storage](../go/internal/storage/) and [application entry point](../go/cmd/maxi-knows/main.go).

### Export and import behaviour

The export script opens SQLite in read-only mode and reads all three tables in one transaction. It creates a new export directory and writes UTF-8 CSV files with headers and quoted fields. It sets a restrictive umask on Linux. It calculates the next user ID as `max(MAX(id), sqlite_sequence.seq) + 1`, treating a missing sequence as zero, so that deleted IDs do not cause the PostgreSQL sequence to restart too early.

The import script uses PostgreSQL server-side `COPY`, expecting `users.csv`, `pages.csv` and `sessions.csv` in `/tmp/` inside the database container. It imports users before sessions to satisfy the foreign key. `HEADER MATCH`, `FORCE_NOT_NULL` and `FORCE_NULL` are used to handle headers and empty values, including nullable page timestamps. The `next_user_id` psql variable is used to restart the identity sequence. The script is intended to run against an empty, initialized target database in a single transaction with `ON_ERROR_STOP=1`.

For future schema changes, add new numbered SQL migration files, review them through pull requests and test them before applying them to production. There is no automated migration runner or migration history table. Schema changes must be applied explicitly in the correct order.

## Historical migration process

### Local rehearsal

The migration was first tested locally using a separate PostgreSQL 18 database and a copy of the SQLite database. The development log records the following rehearsal counts:

| Table | Rows migrated locally |
| --- | ---: |
| `users` | 2,163 |
| `pages` | 51 |
| `sessions` | 789 |

User IDs, password hashes, password reset status and session data were checked. Search, registration, login, logout and sessions were manually tested. The four existing storage tests were adapted to PostgreSQL. The local and production Compose files and the CI workflows were also updated.

Before the production migration, a further dry run in a separate PostgreSQL database tested the reusable export and import scripts together. Row counts, password reset status and the identity sequence were checked. The development log reports that the migration branch was up to date and all CI checks passed before the production migration. These are recorded historical results, not a new test run.

### Production migration

The following sequence documents the completed one-time migration. It is not a routine deployment procedure and should not be rerun against the existing PostgreSQL database.

1. Preserve the existing SQLite application image and Compose configuration for rollback.
2. Inspect the production environment and available disk space, and verify the existing SQLite backup.
3. Prepare PostgreSQL, create the schema and configure and test the restricted application user while the SQLite application remains online.
4. Stop the SQLite application to prevent further writes.
5. Create and verify a final SQLite backup using SQLite's `.backup` command.
6. Export users, pages and sessions from the backup using `scripts/export-sqlite.py`.
7. Transfer the CSV files to the PostgreSQL container and restrict their file permissions.
8. Execute `scripts/import-sqlite.sql` with `ON_ERROR_STOP=1`, `--single-transaction` and the next user ID calculated during export (passed through `psql -v next_user_id=...`).
9. Compare all migrated rows and column values against the final SQLite backup and verify the identity sequence.
10. Create `.postgres-migration-ready`, merge the approved migration changes and allow CI/CD to deploy the PostgreSQL version of the application.
11. Verify production services, the restricted application connection and new writes. Create and test the first PostgreSQL backup and remove temporary migration CSV files.

### Production migration result

| Table | SQLite rows | PostgreSQL rows |
| --- | ---: | ---: |
| `users` | 6,360 | 6,360 |
| `pages` | 51 | 51 |
| `sessions` | 4,882 | 4,882 |
| **Total** | **11,293** | **11,293** |

The migration records report that all migrated row contents matched the final SQLite backup after the expected type conversions. No data loss was detected. The next user ID was set to 6364.

The application was stopped during the final backup, migration, verification and automated deployment to avoid losing writes during the transition. After deployment, all five production containers were reported running, the application connection using the restricted PostgreSQL user was confirmed, and a new user record was verified in PostgreSQL.

## CI/CD and production configuration

The existing GitHub Actions workflows were adapted to run Go storage tests, Docker smoke tests and Playwright E2E tests against temporary PostgreSQL 18 databases. The smoke and E2E workflows load test data from [scripts/smoke-seed.sql](../scripts/smoke-seed.sql); the storage tests initialize and reset their own test data. CI does not require the production database.

After a successful push to `main`, [Go CI](../.github/workflows/ci.yml) builds and publishes the application image to GHCR. [Go CD](../.github/workflows/deployment.yml) is triggered by successful Go CI runs originating from pushes to `main`. It transfers production configuration to the VM and starts the services using Docker Compose. Playwright runs independently and is not a direct dependency of image publication or deployment.

Production requires the following environment variables:

| Variable | Purpose |
| --- | --- |
| `POSTGRES_PASSWORD` | PostgreSQL administrator password |
| `DATABASE_URL` | Application connection URL using `maxiknows_app` |
| `GRAFANA_ADMIN_PASSWORD` | Grafana administrator password |

Database credentials are stored in `.env.production` on the VM. The deployment workflow writes Grafana credentials separately to `.env.grafana`. Neither file should be committed or shared publicly. The production database connection uses the internal Docker network.

The deployment workflow checks that `.env.production` is non-empty and `.postgres-migration-ready` exists before deploying. The marker was created after the one-time data migration was verified; it does not itself run or validate migrations. Future schema changes still require explicit coordination before deployment. See [CI/CD](ci-cd.md).

## Backup and restore

PostgreSQL backups use `pg_dump` in custom archive format (`-Fc`). Backups can be created while the application is running. The following examples preserve the original migration documentation's backup and restore commands, with a generic private directory instead of the original host-specific paths. They require a running database container and are not intended to be run while the VM is shut down.

On the VM, create a backup in a private directory accessible only to the operator:

```bash
mkdir -p -m 700 "$HOME/backups"
(
    umask 077
    set -o noclobber
    sudo docker exec maxi-knows-db-1 pg_dump \
        -U maxiknows_admin -d maxiknows -Fc \
        > "$HOME/backups/maxiknows-$(date -u +%F_%H%M%S).dump"
)
```

Check that `pg_dump` succeeds before using the resulting file. A failed command may leave an incomplete archive. Inspect an archive with `pg_restore --list`.

To test a restore, create a separate empty database, restrict access to it and restore the archive into that database. The following example assumes `maxiknows_restore_test` does not already exist. Set `BACKUP_FILE` to the actual verified archive before running the restore. Stop if database creation or access restriction fails.

```bash
sudo docker exec maxi-knows-db-1 createdb -U maxiknows_admin maxiknows_restore_test

sudo docker exec maxi-knows-db-1 psql -U maxiknows_admin -d postgres \
    -v ON_ERROR_STOP=1 \
    -c 'REVOKE CONNECT ON DATABASE maxiknows_restore_test FROM PUBLIC;'

sudo docker exec -i maxi-knows-db-1 pg_restore \
    -U maxiknows_admin -d maxiknows_restore_test \
    --exit-on-error --single-transaction \
    < "$BACKUP_FILE"
```

After a successful restore, verify the restored data and remove only the temporary restore-test database. Never restore over the active production database as a test.

The migration records report that the first production backup was successfully restored into a separate database, the restored data was verified, and the temporary database was removed. Both the final SQLite backup and the first PostgreSQL backup were copied to a local computer outside the repository and verified using SHA-256 checksums.

Backups contain sensitive data and must be kept private. The PostgreSQL dump includes the application schema, data and object permissions, but not the database server's global roles and their credentials. These must be recreated or recovered separately when restoring to a new server.

Automatic PostgreSQL backups were not configured according to the final migration records. Existing external copies are point-in-time backups, not continuously updated copies of the live database. Earlier SQLite backup automation does not automatically cover PostgreSQL. See [Backup and restore](backup-and-restore.md) for the wider backup strategy and historical SQLite procedures.

## Rollback

The original SQLite database, final SQLite backup, previous Compose configuration and previous Docker image (`maxi-knows:sqlite-rollback`) were retained during the migration.

Before the PostgreSQL application accepts new writes, a rollback can return to the previous SQLite version using the preserved configuration and image, with automated deployments paused. Once PostgreSQL has accepted new writes, reverting to the old SQLite database would lose subsequent changes unless those changes are recovered or migrated back first. The migration records confirm that new writes were made to PostgreSQL after deployment, so a simple rollback to SQLite is no longer a data-preserving recovery method.

A full production rollback has not been rehearsed. The preserved resources provide a recovery option, not an automatic rollback mechanism. Their current availability on the shut-down VM has not been independently checked.

## Verification and limitations

The repository defines the PostgreSQL driver, schema, import/export scripts, Docker configuration and test/deployment workflows. The migration counts, full row comparison, role grants, deployed service checks and successful restore are historical results from the project's migration documentation and development records. They cannot be independently rechecked against the offline VM or private backup files from the repository alone.

Automated schema migrations, automated PostgreSQL backups and a rehearsed production rollback remain unimplemented or unverified as described above. These are limitations of the final setup, not features introduced by this migration.
