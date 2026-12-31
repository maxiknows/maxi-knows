# Maxi Knows

## CI/CD Status

[![Go CI](https://github.com/maxiknows/maxi-knows/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/maxiknows/maxi-knows/actions/workflows/ci.yml)
[![Go CD](https://github.com/maxiknows/maxi-knows/actions/workflows/deployment.yml/badge.svg?branch=main)](https://github.com/maxiknows/maxi-knows/actions/workflows/deployment.yml)
[![Go Lint](https://github.com/maxiknows/maxi-knows/actions/workflows/lint.yml/badge.svg?branch=main)](https://github.com/maxiknows/maxi-knows/actions/workflows/lint.yml)
[![Container Security](https://github.com/maxiknows/maxi-knows/actions/workflows/container-security.yml/badge.svg?branch=main)](https://github.com/maxiknows/maxi-knows/actions/workflows/container-security.yml)
[![Playwright E2E Tests](https://github.com/maxiknows/maxi-knows/actions/workflows/playwright.yml/badge.svg?branch=main)](https://github.com/maxiknows/maxi-knows/actions/workflows/playwright.yml)

Maxi Knows is a DevOps project developed as part of the Datamatiker education at EK. It is based on the legacy WhoKnows application and focuses on modernising, securing, maintaining and deploying an existing system rather than building a new one from scratch.

The original Python application contained intentionally outdated or problematic implementations. During the project, the application was rewritten in Go, migrated from SQLite to PostgreSQL, containerised and deployed through an automated CI/CD pipeline.

**Deployment:** The application is deployed on an Azure VM at https://maxi-knows.dk. Service availability depends on the operational status of the VM. Workflow badges reflect GitHub Actions results, not live service availability.

## Project goals

- Modernise the legacy Python application and refactor the project structure.
- Improve password security, authentication and session management.
- Work with database persistence, SQLite-to-PostgreSQL migration, indexing, backups and recovery.
- Improve maintainability through static analysis, linting and automated testing.
- Collaborate using Git, GitHub Flow, pull requests and shared documentation.
- Automate builds, container publishing and deployment to a Linux VM.
- Monitor service availability, application performance and user behaviour.
- Improve searchable content through structured logging, automated web crawling and scraping.
- Maintain and improve an existing codebase as a team.

## Technologies

| Area | Technologies |
| --- | --- |
| Application | Go 1.27.5, `net/http`, `html/template`, HTML, CSS, JavaScript |
| Database | PostgreSQL 18, `database/sql`, pgx, raw SQL |
| Infrastructure | Azure VM, AlmaLinux, Docker, Docker Compose, Nginx |
| Security | bcrypt, SSH keys, HTTPS (Let's Encrypt), firewalld, Fail2ban |
| Version control and automation | Git, GitHub, GitHub Actions, GitHub Container Registry |
| Testing | Go tests, Playwright (Chromium), smoke tests |
| Code quality | SonarQube Cloud, Qlty, golangci-lint, Hadolint, govulncheck, Trivy |
| Monitoring and logging | Prometheus, Grafana, Postman, Go slog |
| External APIs | Open-Meteo, Nominatim, Wikipedia OpenSearch API |
| Crawling and scraping | Colly, cron, Bash, flock |
| Historical technologies | Python, Flask and SQLite |

## System overview

The Go application is a server-rendered monolith providing search, user registration, login, logout, password changes, weather and location lookups. The application stores users, pages and sessions in PostgreSQL. The legacy Python application is retained in the repository for reference and is not part of the final deployment.

The production configuration defines five long-running Docker Compose services on one Azure VM: the Go application, PostgreSQL, Nginx, Prometheus and Grafana. A separate crawler service runs every 30 minutes through a scheduled cron job to enrich searchable content based on structured search logs.

Nginx handles HTTPS and routes traffic to the application or Grafana. PostgreSQL, Prometheus and Grafana use persistent Docker volumes.

See [System architecture](docs/system-architecture.md) and [PostgreSQL migration](docs/postgresql-migration.md) for details.

## Local development

The local Docker Compose setup runs the Go application and a separate PostgreSQL database. Docker with Compose is required; Go is only required on the host if running the application or Go tests directly.

From the repository root, create a local `.env.postgres` file:

```dotenv
POSTGRES_DB=maxiknows
POSTGRES_USER=maxiknows
POSTGRES_PASSWORD=REPLACE_WITH_LOCAL_PASSWORD
```

Replace the placeholder with a development-only, URL-safe password. Keep the environment file out of Git and never use production credentials or production data for local tests.

Start the database:

```sh
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml up -d db
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml ps
```

Wait until the database is healthy. On a newly created, empty database, apply the schema once. In PowerShell, run:

```powershell
Get-Content -Raw .\go\migrations\001_initial_schema.sql | docker compose --env-file .env.postgres -f compose.postgres-dev.yaml exec -T db psql -U maxiknows -d maxiknows -v ON_ERROR_STOP=1 --single-transaction -f -
```

Do not reapply the initial schema to an existing database. The application does not initialise the schema automatically.

Start the application:

```sh
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml up -d --build
```

Open [http://localhost:8080](http://localhost:8080). The database is exposed locally on port `5433`. A newly initialised database contains no searchable pages until data is inserted; the production dataset is not included in the repository export. For optional test data, see [Playwright E2E testing](docs/playwright-e2e-testing.md).

Stop the local services without removing the database volume:

```sh
docker compose --env-file .env.postgres -f compose.postgres-dev.yaml down
```

See [PostgreSQL migration – local development](docs/postgresql-migration.md#local-development) for direct Go execution and database test setup.

## Testing and CI/CD

- [Go CI](.github/workflows/ci.yml) runs checks, tests, builds and Docker smoke tests, and publishes the application image to GHCR following successful checks on `main`.
- [Go CD](.github/workflows/deployment.yml) is configured to deploy after a successful Go CI run on `main`, using SSH and Docker Compose, followed by a smoke test over HTTPS.
- [Go Lint](.github/workflows/lint.yml) runs golangci-lint.
- [Container Security](.github/workflows/container-security.yml) scans the Docker image for HIGH and CRITICAL vulnerabilities using Trivy.
- [Playwright](.github/workflows/playwright.yml) runs browser-based end-to-end tests against a separate PostgreSQL test database. It is not a direct dependency of the image publishing or deployment workflow.

Continuous deployment requires the Azure VM to be available. CI checks and image publication can run independently of VM availability.

See [CI/CD](docs/ci-cd.md), [Playwright E2E testing](docs/playwright-e2e-testing.md) and [Development guidelines](DEVELOPMENT_GUIDELINES.md).

## Code quality

**SonarQube Cloud**

[![Quality gate](https://sonarcloud.io/api/project_badges/quality_gate?project=maxiknows_maxi-knows)](https://sonarcloud.io/summary/new_code?id=maxiknows_maxi-knows)

[![Reliability Rating](https://sonarcloud.io/api/project_badges/measure?project=maxiknows_maxi-knows&metric=reliability_rating)](https://sonarcloud.io/summary/new_code?id=maxiknows_maxi-knows)
[![Security Rating](https://sonarcloud.io/api/project_badges/measure?project=maxiknows_maxi-knows&metric=security_rating)](https://sonarcloud.io/summary/new_code?id=maxiknows_maxi-knows)
[![Maintainability Rating](https://sonarcloud.io/api/project_badges/measure?project=maxiknows_maxi-knows&metric=sqale_rating)](https://sonarcloud.io/summary/new_code?id=maxiknows_maxi-knows)

**Qlty**

[![Maintainability](https://qlty.sh/gh/maxiknows/projects/maxi-knows/maintainability.svg)](https://qlty.sh/gh/maxiknows/projects/maxi-knows)

See [Software quality](docs/software-quality.md) for the tools, findings, improvements and limitations.

## Project structure

```text
maxi-knows/
├── .github/              # Workflows, linter configuration and templates
├── data/                 # Historical SQLite data directory
├── docs/                 # Technical documentation
├── go/                   # Current Go application
│   ├── cmd/crawler/      # Search log analysis, crawling and scraping
│   ├── cmd/maxi-knows/   # Application entry point
│   ├── internal/        # auth, geo, handlers, monitoring and storage
│   ├── migrations/      # PostgreSQL schema
│   ├── static/          # CSS
│   ├── templates/       # Server-rendered HTML
│   └── tests/e2e/       # Playwright tests
├── grafana/              # Dashboard configuration
├── legacy-python/        # Historical Python implementation
├── nginx/                # Reverse proxy configuration
├── scripts/              # Migration, smoke-test and crawler scripts
├── compose.yaml          # Production services
├── compose.postgres-dev.yaml # Local development services
├── Dockerfile            # Application image
└── prometheus.yml        # Metrics collection configuration
```

See [Project structure](docs/project-structure.md) for the complete structure and historical refactoring.

## Documentation

| Topic | Document |
| --- | --- |
| Architecture | [System architecture](docs/system-architecture.md), [Project structure](docs/project-structure.md) |
| Database | [PostgreSQL migration](docs/postgresql-migration.md), [Database indexing](docs/database-indexing.md), [Backup and restore](docs/backup-and-restore.md) |
| Security | [Authentication](docs/authentication.md), [HTTPS and domain](docs/https-and-domain.md), [SSH access](docs/ssh-access.md), [Fail2ban](docs/fail2ban.md) |
| Automation and quality | [CI/CD](docs/ci-cd.md), [Software quality](docs/software-quality.md), [Playwright E2E testing](docs/playwright-e2e-testing.md), [Development guidelines](DEVELOPMENT_GUIDELINES.md) |
| Operations | [Monitoring](docs/monitoring.md), [Logging](docs/logging.md), [Service level agreement](docs/sla.md) |
| Content enrichment | [Crawling and scraping](docs/crawling-and-scraping.md) |
| Project history | [Choices and challenges](docs/choices-and-challenges.md) |

## Historical implementation and limitations

The Go application previously used SQLite, including automated SQLite backups. PostgreSQL now replaces SQLite in the application, development and CI environments. PostgreSQL backups and a restore test were completed during the migration, but recurring PostgreSQL backups were not automated. Schema migrations still require manual coordination, and automated rollback is not implemented.

## License

[MIT License](LICENSE).
