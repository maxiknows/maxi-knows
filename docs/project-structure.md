# Project structure

MaxiKnows is organised as a monorepo containing the Go application, the original Python implementation, deployment configuration, tests and documentation. The Go application is the active implementation; `legacy-python/` is retained as a historical reference.

## Repository layout

The following tree combines the available repository snapshot with the documentation files prepared for the final project. Local files and runtime data are not included. The final committed layout should be confirmed against the updated repository.

```text
maxi-knows/
├── .github/
│   ├── ISSUE_TEMPLATE/
│   │   └── custom.md
│   ├── linters/
│   │   └── .golangci.yml
│   ├── workflows/
│   │   ├── ci.yml
│   │   ├── container-security.yml
│   │   ├── deployment.yml
│   │   ├── lint.yml
│   │   └── playwright.yml
│   └── PULL_REQUEST_TEMPLATE.md
├── data/
│   └── README.md
├── docs/
│   ├── authentication.md
│   ├── backup-and-restore.md
│   ├── choices-and-challenges.md
│   ├── ci-cd.md
│   ├── crawling-and-scraping.md
│   ├── database-indexing.md
│   ├── fail2ban.md
│   ├── https-and-domain.md
│   ├── logging.md
│   ├── monitoring.md
│   ├── playwright-e2e-testing.md
│   ├── postgresql-migration.md
│   ├── project-structure.md
│   ├── sla.md
│   ├── software-quality.md
│   ├── ssh-access.md
│   └── system-architecture.md
├── go/
│   ├── cmd/
│   │   ├── crawler/
│   │   │   ├── batch.go
│   │   │   ├── database.go
│   │   │   ├── main.go
│   │   │   └── wikipedia.go
│   │   └── maxi-knows/
│   │       └── main.go
│   ├── internal/
│   │   ├── auth/
│   │   │   ├── password.go
│   │   │   └── session.go
│   │   ├── geo/
│   │   │   ├── cache.go
│   │   │   ├── client.go
│   │   │   ├── coords.go
│   │   │   └── service.go
│   │   ├── handlers/
│   │   │   ├── api.go
│   │   │   ├── auth.go
│   │   │   ├── change_password.go
│   │   │   ├── geo.go
│   │   │   ├── pages.go
│   │   │   ├── password_gate.go
│   │   │   └── routes.go
│   │   ├── monitoring/
│   │   │   ├── metrics.go
│   │   │   ├── middleware.go
│   │   │   └── search_logging.go
│   │   └── storage/
│   │       ├── change_password.go
│   │       ├── queries.go
│   │       ├── sessions.go
│   │       ├── users.go
│   │       └── users_test.go
│   ├── migrations/
│   │   └── 001_initial_schema.sql
│   ├── static/
│   │   └── style.css
│   ├── templates/
│   │   ├── about.html
│   │   ├── change-password.html
│   │   ├── layout.html
│   │   ├── login.html
│   │   ├── register.html
│   │   └── search.html
│   ├── tests/
│   │   └── e2e/
│   │       ├── tests/
│   │       │   ├── auth.spec.js
│   │       │   ├── homepage.spec.js
│   │       │   └── search.spec.js
│   │       ├── package.json
│   │       └── playwright.config.js
│   ├── go.mod
│   └── go.sum
├── grafana/
│   └── dashboard.json
├── legacy-python/
│   ├── backend/
│   │   ├── static/
│   │   │   └── style.css
│   │   ├── templates/
│   │   │   ├── about.html
│   │   │   ├── layout.html
│   │   │   ├── login.html
│   │   │   ├── register.html
│   │   │   └── search.html
│   │   ├── app.py
│   │   ├── app_tests.py
│   │   └── requirements.txt
│   ├── backend.py
│   ├── Makefile
│   ├── README.md
│   └── run_forever.sh
├── nginx/
│   └── nginx.conf
├── scripts/
│   ├── export-sqlite.py
│   ├── import-sqlite.sql
│   ├── run-crawler.sh
│   ├── smoke-seed.sql
│   └── smoke.sh
├── .dockerignore
├── .env.example
├── compose.postgres-dev.yaml
├── compose.yaml
├── DEVELOPMENT_GUIDELINES.md
├── Dockerfile
├── go.mod
├── LICENSE
├── prometheus.yml
└── README.md
```

## Go application

The application module is [`go/go.mod`](../go/go.mod). The repository also contains a separate root-level `go.mod` with the module name `smoke.db`. The application build and Go tests use the module in `go/`, not the root module. The purpose of the remaining root module is not documented in the available sources.

| Directory | Responsibility |
| --- | --- |
| `go/cmd/maxi-knows/` | Application entry point: opens and verifies the PostgreSQL connection, registers routes and configures the HTTP server and middleware. |
| `go/cmd/crawler/` | Separate executable for search log analysis, Wikipedia article discovery, scraping and PostgreSQL imports. |
| `go/internal/auth/` | Password hashing and verification, session token generation and hashing, and logged-in user lookup. |
| `go/internal/geo/` | External weather and location API clients, coordinate validation and in-memory caching. |
| `go/internal/handlers/` | HTTP routing, HTML rendering, search and authentication endpoints, and the password-change gate. |
| `go/internal/monitoring/` | Prometheus metrics, HTTP instrumentation, database-backed user metrics and structured search logging. |
| `go/internal/storage/` | SQL queries and database operations for users, sessions, password changes and search; also contains PostgreSQL integration tests. |
| `go/migrations/` | Version-controlled PostgreSQL schema. |
| `go/templates/` | Server-rendered HTML templates, including the shared layout. |
| `go/static/` | Stylesheet served by the application. |
| `go/tests/e2e/` | Playwright configuration, dependencies and browser tests. |

The `cmd/` directory contains executable entry points. The `internal/` directory separates application responsibilities into packages and restricts their import to the enclosing Go project. The Dockerfile builds both the application and crawler executables and copies them into the same runtime image along with templates and static files.

## Infrastructure and automation

| Path | Responsibility |
| --- | --- |
| [`Dockerfile`](../Dockerfile) | Multi-stage build of the Go application and crawler executables. |
| [`compose.yaml`](../compose.yaml) | Production configuration for the application, PostgreSQL, Nginx, Prometheus, Grafana and scheduled crawler. |
| [`compose.postgres-dev.yaml`](../compose.postgres-dev.yaml) | Local development configuration for PostgreSQL and the application. |
| [`nginx/nginx.conf`](../nginx/nginx.conf) | Reverse proxy and HTTPS configuration. |
| [`prometheus.yml`](../prometheus.yml) | Prometheus scrape configuration. |
| [`grafana/dashboard.json`](../grafana/dashboard.json) | Grafana dashboard definition. |
| [`.env.example`](../.env.example) | Environment variable template with placeholder values, not production credentials. |
| `.github/workflows/` | Go CI, deployment, linting, container security scanning and Playwright workflows. |
| `.github/linters/` | Go lint configuration. |
| `.github/PULL_REQUEST_TEMPLATE.md` and `.github/ISSUE_TEMPLATE/` | Templates for pull requests and issues. |
| [`scripts/export-sqlite.py`](../scripts/export-sqlite.py) and [`scripts/import-sqlite.sql`](../scripts/import-sqlite.sql) | Retained utilities for the completed SQLite-to-PostgreSQL migration. |
| [`scripts/smoke-seed.sql`](../scripts/smoke-seed.sql) | Test data for temporary PostgreSQL databases used by CI. |
| [`scripts/smoke.sh`](../scripts/smoke.sh) | HTTP smoke tests used in CI and after deployment. |
| [`scripts/run-crawler.sh`](../scripts/run-crawler.sh) | Collects application logs and executes the crawler as a temporary Docker container. |

Host-level SSH, firewall and Fail2ban configuration is separate from the application repository and Docker Compose. The production configuration describes the deployed system. Service availability depends on the operational status of the Azure VM.

## Database and local files

PostgreSQL is the active database technology. The schema is defined in [`go/migrations/001_initial_schema.sql`](../go/migrations/001_initial_schema.sql), and PostgreSQL data is persisted in a named Docker volume in both Compose configurations. The production database is not stored in `data/` or committed to Git.

The `data/` directory previously contained the SQLite database (`whoknows.db`). The updated [data README](../data/README.md) explains the directory’s historical role and the current PostgreSQL storage model. SQLite database files and migration exports should be kept outside version control, as should real environment files, private keys, backups and other sensitive runtime data.

The earlier structure also listed `.idea/` (local IDE configuration), `.venv/` (local Python virtual environment), `.gitignore` and `.gitattributes`. The first two were described as ignored local directories. The current repository export does not include `.gitignore` or `.gitattributes`, so their present contents and existence cannot be confirmed from this snapshot. Generated dependencies and test reports are likewise not represented by the tree.

## Historical structure and refactoring

- The original Python implementation was initially stored in `src/` alongside `go/`. It was subsequently moved into `legacy-python/` to distinguish the legacy implementation from the Go rewrite. The earlier project tree also listed `legacy-python/backup_files/` and `legacy-python/schema.sql`; neither appears in the current snapshot.
- The first Go implementation stored `init_db.go` and `queries.go` in `internal/storage/`. Both initially contained a `main()` function, resulting in a redeclaration error. The storage package was refactored and database initialisation was moved into a separate `go/cmd/init-db/` executable. These were historical SQLite components; neither `init_db.go` nor `cmd/init-db/` appears in the current structure. The PostgreSQL schema is now maintained as SQL under `go/migrations/`.
- As the application grew, HTTP handlers, authentication, database queries and geolocation logic were moved out of `main.go` into packages with separate responsibilities. This refactoring also exposed concurrency and authentication issues, as recorded in the project decision log. The current `main.go` primarily connects the components and starts the server.
- The migration to PostgreSQL replaced the previous SQLite database file and `DB_PATH` configuration with a PostgreSQL connection through `DATABASE_URL`. The legacy application and migration utilities remain in the repository as references to the earlier system.

## Related documentation

- [Project decisions and challenges](choices-and-challenges.md)
- [PostgreSQL migration](postgresql-migration.md)
- [Playwright E2E testing](playwright-e2e-testing.md)
- [Fail2ban](fail2ban.md)
- [Development guidelines](../DEVELOPMENT_GUIDELINES.md)
- [Project README](../README.md)
- [Logging](logging.md)
- [Crawling and scraping](crawling-and-scraping.md)
