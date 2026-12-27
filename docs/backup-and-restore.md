# Backup and Restore

## Current backup strategy

Maxi Knows was migrated from SQLite to PostgreSQL 18. In the final deployment, PostgreSQL ran in a Docker container on the Azure VM and stored its data in the persistent `postgres_data` volume. The VM has since been shut down. The volume preserves data when containers are recreated, but it is not a backup and does not protect against loss of the VM or its storage.

Manual PostgreSQL backups have been created and tested. Automatic PostgreSQL backups have not been configured. The previous automated SQLite backup solutions described below do not back up the current PostgreSQL database.

## PostgreSQL backup

Backups are created using `pg_dump` in PostgreSQL's custom archive format (`-Fc`). This allows a consistent database backup to be created while the application is running. The database administrator role, `maxiknows_admin`, is used for backup and recovery rather than the restricted application role.

The archive contains the application database schema, data and object permissions. PostgreSQL's global roles and their credentials are not included in a database-level dump and must be recovered or recreated separately when restoring to a new PostgreSQL server.

The commands for creating a backup and restoring it into a separate test database are documented in [PostgreSQL Migration](postgresql-migration.md#backup-and-restore).

### Storage and verification

- Store backup files in a private directory outside the Git repository with restricted file permissions.
- Check that the backup command completed successfully before treating the archive as valid.
- Use `pg_restore --list` to inspect the archive. This is not a substitute for a restore test.
- Keep a separate copy outside the VM. Compare SHA-256 checksums before and after transfer to verify that the copied file matches the original.
- Do not commit or publicly share backup files. They contain sensitive application data, including account information and password hashes.

### Restore testing

The first production PostgreSQL backup was restored into a separate test database. The restored data was verified, and the temporary database was removed afterwards. The final SQLite backup and the first PostgreSQL backup were also copied to a computer outside the VM, and the downloaded files were verified against the originals using SHA-256 checksums.

A restore test should use a separate empty database with restricted access. Never restore over the active production database just to test a backup. After restoring, check the schema, data and relevant constraints and sequences before treating the backup as usable. A recovery onto a replacement server must also account for database roles, permissions and deployment configuration.

## Previous SQLite backup strategy (historical)

Before the PostgreSQL migration, the application used a SQLite database file. Several backup methods were implemented or documented during the semester.

### Manual off-VM backups

Before automated backups were set up, a copy of the SQLite database was created manually on the VM over SSH, transferred to a local computer using SCP and then uploaded to the group's shared Google Drive.

This provided an off-VM copy, but depended on someone performing the backup and transfer manually. The development log does not specify the database copy command, a schedule or an integrity check for this particular backup. It is not established whether the shared copy is still available. Database backups contain sensitive data and must only be stored in locations with appropriately restricted access.

### Scheduled backups on the VM

The original setup used a shell script and a daily schedule:

- A backup was created each day at 02:00 UTC using SQLite's `.backup` command rather than copying the active database file directly.
- `PRAGMA integrity_check` was used to verify the resulting database file.
- Backups on the VM had a retention period of 14 days.
- The script could also be run manually before major deployments or database changes.

A separate PowerShell script downloaded the latest backup from the VM using SCP. Windows Task Scheduler was configured to run it weekly. Duplicate downloads were avoided, and the local retention period was eight weeks.

### Local backup on Windows login

A second approach was documented during the SQLite phase. A shell script connected to the VM over SSH, used Python's SQLite backup API to create an in-memory snapshot of the active database, and streamed an SQL export to a temporary local SQLite database.

The script was designed to:

- Run at Windows login and create at most one successful backup per calendar day.
- Prevent concurrent backup jobs and avoid overwriting existing backups.
- Verify database integrity and the presence of the expected `users` and `pages` tables before saving the final file.
- Keep the backup files private.

This method depended on the computer being started and a user logging in. No backup would be created on days when that did not happen.

### Previous recovery experience

A previous SQLite backup was restored to the replacement Azure VM. The application service was stopped, the backup passed an integrity check, the database file was replaced and the service was restarted. Startup was successful according to the logs; complete application-level verification was not recorded at that point.

The earlier schedules, retention periods and scripts describe historical configurations, not the current PostgreSQL backup policy. Continuous operation of every SQLite backup job after the VM replacement was not verified. These scripts must not be used as PostgreSQL backup tools.

## Recovery limitations and future improvements

- Automatic PostgreSQL backups, retention and scheduled external copies remain to be configured.
- Existing external backups are point-in-time copies. Changes made after the last backup may be lost if the database needs to be restored.
- The restore test used a separate database on the existing server. A full disaster recovery onto a replacement VM has not been rehearsed.
- The SQLite database, previous application image and Compose configuration were retained during migration. They are not an automatic rollback mechanism, and reverting to SQLite after new PostgreSQL writes would lose those changes unless they are recovered separately.
- The backup commitment in the existing [SLA](sla.md) must be reviewed against the current PostgreSQL setup. The earlier daily backup commitment is not currently met by an automated PostgreSQL process.

If the project continues, priorities would be to automate `pg_dump`, verify each backup, define retention and access policies, maintain protected copies outside the VM, and regularly test recovery. These are proposed improvements, not implemented features.

## Related documentation

- [PostgreSQL migration and recovery commands](postgresql-migration.md)
- [Production Docker Compose configuration](../compose.yaml)
- [Service level agreement](sla.md)
