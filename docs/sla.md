# Service Level Agreement (SLA)

## Purpose and status

This Service Level Agreement defines the service scope, performance targets, maintenance policy, security measures, incident response, backup policy and compliance considerations for Maxi-Knows.

The original agreement was intended to remain valid throughout the examination period. The targets below retain the original commitments for the operational service. The Azure VM has since been shut down at the end of project operations. The service is therefore no longer available from that deployment, and ongoing compliance with the operational targets is not claimed. No revised agreement or extension of the operating period is documented.

## 1. Service scope

The agreement covers the public application at `https://maxi-knows.dk` and the following API endpoints:

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/search` | Search stored pages |
| POST | `/api/register` | Create a user account |
| POST | `/api/login` | Log in |
| POST | `/api/logout` | Log out |
| GET | `/api/weather` | Get weather information |
| GET | `/api/location` | Get location information |

The final application also implements `POST /api/change-password`. This endpoint was not explicitly listed in the original SLA. Its inclusion here describes the current application, rather than a separately agreed service commitment.

Web crawlers and the Grafana monitoring dashboard are excluded from the original SLA. The internal Prometheus metrics endpoint is not a public application service.

See [route definitions](../go/internal/handlers/routes.go) and [system architecture](system-architecture.md).

## 2. Performance metrics

| Service level objective (SLO) | Measurement (SLI) |
| --- | --- |
| 95% uptime per month | Availability of the monitored HTTP endpoint, checked every 60 minutes during operation. |
| 95% of search requests complete in under 500 ms | Proportion of search requests with a server-side duration below 500 ms. |

### Measurement and limitations

Postman monitoring was configured to check the search API once per hour. This interval was chosen within the available request allowance. Short outages between checks may not be detected, and the availability of one monitored endpoint does not establish that every endpoint works.

The application exposes a Prometheus request-duration histogram, `maxiknows_request_duration_seconds`. It records application HTTP request durations across routes, excluding `/metrics`, without a route or search-source label. The current histogram therefore cannot isolate search request latency to demonstrate compliance with the search-specific target. A low average HTTP response time does not establish that 95% of search requests are below 500 ms.

The original SLA does not define the treatment of planned downtime, the exact monthly uptime calculation or a search-specific reporting period. No complete verification of either target is documented for the final deployment.

See [monitoring](monitoring.md), the [metrics implementation](../go/internal/monitoring/metrics.go) and [monitoring middleware](../go/internal/monitoring/middleware.go).

## 3. Maintenance

The original maintenance policy requires planned downtime to be announced at least 24 hours in advance. No specific announcement channel or exception policy is defined in the original SLA.

## 4. Security measures

The final deployment was configured to use the following protections:

- Public HTTP traffic is redirected to HTTPS by Nginx, using a Let's Encrypt certificate for HTTPS connections.
- New passwords are hashed with bcrypt. Legacy MD5 hashes are upgraded to bcrypt following successful authentication. Accounts marked for a mandatory password change must complete that flow as implemented by the application.
- SSH access uses key-based authentication rather than password authentication. Fail2ban was configured on the VM to temporarily ban IP addresses associated with repeated failed SSH authentication attempts.

These measures reduce security risks but do not constitute a guarantee against breaches. They describe the configuration during operation, not a currently running service.

See [HTTPS and domain](https-and-domain.md), [authentication](authentication.md), [SSH access](ssh-access.md) and [Fail2ban](fail2ban.md).

## 5. Incident response

Incidents are reported through monitoring and GitHub Issues.

| Severity | Example | Original response target |
| --- | --- | --- |
| Critical | Service unavailable | Within one week, excluding public holidays |
| Minor | A broken feature | Within one week |

These are response targets, not guaranteed resolution times. The original agreement does not specify a separate resolution deadline or an escalation procedure.

## 6. Backups and recovery

### Original service commitments

- Create a database backup every 24 hours.
- Retain backups for one week.
- Keep external copies, including the group's Google Drive and a local computer.
- Test database restoration.

### Implementation and status

The historical SQLite deployment used database backup routines and external copies. The original SLA's one-week retention target is distinct from the actual retention settings of individual historical backup routines.

Following the PostgreSQL migration, the project uses `pg_dump` and `pg_restore` for backup and recovery. The first production PostgreSQL backup was restored into a separate test database. The final SQLite backup and the first PostgreSQL backup were also copied to a local computer and verified using SHA-256 checksums.

Automatic PostgreSQL backups were not configured in the final deployment. Consequently, the original daily backup frequency and ongoing retention policy are not verified for PostgreSQL. The documented PostgreSQL backup and restore procedure is a point-in-time recovery mechanism, not evidence that the recurring SLA commitment was met. The continued availability of shared-drive copies of the final PostgreSQL database has not been verified.

See [backup and restore](backup-and-restore.md) and [PostgreSQL migration](postgresql-migration.md).

## 7. Breaches and postmortems

The original agreement requires breaches to be documented through postmortems. No compensation scheme is specified, and the agreement does not define a separate breach-notification deadline.

## 8. Compliance and personal data

GDPR was identified as a compliance requirement in the original SLA. The original description of stored data listed usernames, email addresses and password hashes only. This description is incomplete for the final database schema.

The final application database contains:

- User account data: user IDs, usernames, email addresses, password hashes and mandatory-password-change flags.
- Session data: hashed session tokens, associated user IDs and expiration timestamps.
- Search page data: titles, URLs, languages, update timestamps and page content.

The schema is not a complete inventory of all personal data processed by the system, including external services, infrastructure logs or backups. Password hashing and limiting stored account information are security and data protection measures, but they do not establish GDPR compliance by themselves. A complete compliance assessment is not documented, and this agreement does not claim that one has been performed.

See the [database schema](../go/migrations/001_initial_schema.sql) and [authentication](authentication.md).
