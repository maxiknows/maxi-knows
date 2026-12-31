# System Architecture

## Overview

Maxi Knows is a search application implemented in Go. The frontend and backend are deployed together as a monolith. The application uses server-side rendering with `html/template`, CSS and JavaScript. HTTP routing is handled by Go's standard library (`net/http`), without a separate web framework.

The repository is a monorepo containing the Go application, the original Python application, infrastructure configuration, tests and documentation. The legacy Python application is retained as a reference and is not part of the production Docker Compose stack.

## Production infrastructure

The production setup uses a single Azure VM running AlmaLinux 9.8.
The [production Compose configuration](../compose.yaml) defines five long-running services and a scheduled crawler service.
The services communicate over the default Compose network.

```mermaid
flowchart TD
    Browser[Web browser]
    Weather[Open-Meteo]
    Location[Nominatim]
    Wiki[Wikipedia]

    subgraph VM[Azure VM - AlmaLinux]
        Cron[Cron job]
        Script[run-crawler.sh]

        subgraph Compose[Docker Compose network]
            Nginx[Nginx]
            App[Go application]
            DB[(PostgreSQL 18)]
            Prom[Prometheus]
            Graf[Grafana]
            Crawler[Crawler and scraper]
            DBVol[(postgres_data)]
            PromVol[(prometheus_data)]
            GrafVol[(grafana_data)]

            Nginx -->|HTTP 8080| App
            Nginx -->|HTTP 3000| Graf
            App -->|SQL 5432| DB
            Prom -->|Scrape /metrics| App
            Graf -.->|Prometheus data source| Prom
            Crawler -->|SQL 5432| DB
            DB --- DBVol
            Prom --- PromVol
            Graf --- GrafVol
        end

        Cron -->|Every 30 minutes| Script
        App -->|Docker search logs| Script
        Script -->|Start container and pipe logs| Crawler
    end

    Browser -->|HTTP 80 / HTTPS 443| Nginx
    App -->|HTTPS| Weather
    App -->|HTTPS| Location
    Crawler -->|HTTPS API and article requests| Wiki
```

The arrows show request or query direction. The dashed connection shows the intended Grafana data source connection; the dashboard is supplied in the repository, but its active data source configuration on the VM is not independently verified.

| Service | Responsibility | Port |
| --- | --- | --- |
| `nginx` | TLS termination, HTTP redirect and reverse proxy | 80, 443 (published) |
| `maxi-knows` | Go application and HTTP API | 8080 (internal) |
| `db` | PostgreSQL 18 database | 5432 (internal) |
| `prometheus` | Metrics collection and storage | 9090 (internal) |
| `grafana` | Monitoring dashboards | 3000 (internal) |
| `crawler` | Scheduled web crawling, scraping and content enrichment | No published port |

Only Nginx publishes container ports to the host. Nginx forwards application requests to `maxi-knows:8080` and requests under `/grafana/` to `grafana:3000`. HTTP requests on port 80 are redirected to HTTPS. The exact `/metrics` path is blocked at Nginx, while Prometheus can access it directly through the Compose network.

The five long-running services have the `unless-stopped` restart policy. The crawler uses the `no` restart policy
and runs as a temporary container triggered by a cron job.
The application depends on the PostgreSQL health check and verifies its database connection before starting the HTTP server. The Compose network is not configured as an isolated, internet-disabled network; the application needs outbound access to external APIs.

### Persistent storage

| Volume | Container mount | Purpose |
| --- | --- | --- |
| `postgres_data` | `/var/lib/postgresql` | PostgreSQL data |
| `prometheus_data` | `/prometheus` | Collected metrics |
| `grafana_data` | `/var/lib/grafana` | Grafana data and configuration |

Named volumes preserve data when containers are recreated, provided the volumes themselves are retained. They do not replace backups. Nginx uses read-only bind mounts for its configuration and TLS certificates; the private certificate key is not part of the repository.

## Application structure

The [application entry point](../go/cmd/maxi-knows/main.go) opens the PostgreSQL connection using `database/sql` and the pgx driver, registers HTTP routes and starts the server on port 8080. It also installs monitoring middleware, Go's cross-origin protection and the required-password-change middleware.

| Directory | Responsibility |
| --- | --- |
| `go/cmd/maxi-knows/` | Application entry point and server setup |
| `go/cmd/crawler/` | Search log analysis, Wikipedia article discovery, scraping and database import |
| `go/internal/handlers/` | Routes, HTTP handlers, HTML rendering and API responses |
| `go/internal/storage/` | SQL queries and database access |
| `go/internal/auth/` | Password hashing and session token handling |
| `go/internal/geo/` | External API clients, coordinate processing and caching |
| `go/internal/monitoring/` | Prometheus metrics, HTTP monitoring middleware and structured search logging |
| `go/templates/` | Server-rendered HTML templates |
| `go/static/` | Static assets |
| `go/migrations/` | Version-controlled PostgreSQL schema |
| `go/tests/e2e/` | Playwright browser tests |

The [Dockerfile](../Dockerfile) uses a multi-stage build. The builder compiles both the Go application and the crawler.
The runtime image uses Debian Bookworm Slim and includes both executables, templates, static assets and CA certificates for outgoing HTTPS requests. Both executables run as a
non-root user.

## Database model

PostgreSQL stores user accounts, searchable page content and sessions. The schema is defined in [001_initial_schema.sql](../go/migrations/001_initial_schema.sql). SQL is written directly without an ORM.

```mermaid
erDiagram
    users ||--o{ sessions : has
    users {
        BIGINT id PK
        TEXT username UK
        TEXT email UK
        TEXT password
        BOOLEAN must_change_password
    }
    sessions {
        TEXT token_hash PK
        BIGINT user_id FK
        BIGINT expires_at
    }
    pages {
        TEXT title PK
        TEXT url UK
        TEXT language
        TIMESTAMP last_updated
        TEXT content
    }
```

A user can have zero or more sessions. Each session belongs to exactly one user. The `pages` table is independent of the other tables. User IDs are generated by a PostgreSQL identity column. The `language` column accepts `en` or `da`, with `en` as the default. Session expiry is stored as a Unix timestamp in seconds. Passwords and session tokens are stored as hashes rather than plaintext values.

Search uses parameterized SQL with a language filter and PostgreSQL's `ILIKE` operator for case-insensitive pattern matching. The web search currently requests English pages. The schema does not define additional search-specific indexes or full-text search.

The application connects using `DATABASE_URL`. Production uses a restricted application database role separate from the administrator role. Schema initialization and changes are handled explicitly using SQL files rather than automatically at application startup.

## External APIs and caching

The browser requests coordinates through its Geolocation API. The Go application uses these coordinates to retrieve weather and location information through two external services.

| External API | Application endpoint | Cache TTL |
| --- | --- | --- |
| Open-Meteo | `GET /api/weather` | 15 minutes |
| Nominatim (OpenStreetMap) | `GET /api/location` | 24 hours |

Coordinates are rounded to two decimal places to allow nearby requests to reuse cache entries. Nominatim is queried for city-level rather than street-level detail. The outbound HTTP client has a five-second timeout. Successful responses are cached in application memory, not in PostgreSQL, and cached values are lost when the process restarts.

## Development and deployment environments

The [local Compose configuration](../compose.postgres-dev.yaml) builds the application locally and runs PostgreSQL separately. The application is published on loopback port 8080 and PostgreSQL on loopback port 5433. Local development uses a private `.env.postgres` file.

Production pulls the application image from GitHub Container Registry (GHCR). Docker Compose loads database and Grafana configuration from environment files on the VM. CI and E2E tests use separate test databases and do not depend on production data. See the [CI/CD documentation](ci-cd.md) and [PostgreSQL migration documentation](postgresql-migration.md) for setup and deployment details.

## Architectural limitations

- All production services run on one VM, which is a single point of failure.
- There is no configured redundant application instance, load balancer or PostgreSQL replica in the production Compose setup.
- Container restarts and the database startup health check improve recovery from certain failures but do not provide high availability.
- Monitoring runs on the same VM as the application, so a VM outage can also interrupt monitoring.
- Weather and location features depend on external services. Their availability is outside the application's control.

This document describes the configured architecture, not a live availability or performance assessment. The repository and project documentation establish the setup; active VM, firewall and monitoring settings have not been independently rechecked.

## Related documentation

- [Project structure](project-structure.md)
- [Authentication](authentication.md)
- [Domain, HTTPS and Nginx](https-and-domain.md)
- [PostgreSQL migration](postgresql-migration.md)
- [Backup and restore](backup-and-restore.md)
- [Monitoring](monitoring.md)
- [CI/CD](ci-cd.md)
- [Logging](logging.md)
- [Crawling and scraping](crawling-and-scraping.md)
