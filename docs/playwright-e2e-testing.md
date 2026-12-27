# Playwright End-to-End Testing

## Purpose

MaxiKnows uses Playwright to test selected user flows in a real browser. These end-to-end (E2E) tests exercise the server-rendered frontend, Go backend and PostgreSQL database together, complementing the existing integration and smoke tests.

## Test structure

The tests are written in JavaScript using `@playwright/test` and are maintained separately from the Go application in [`go/tests/e2e/`](../go/tests/e2e/).

The [Playwright configuration](../go/tests/e2e/playwright.config.js) defines Chromium as the only browser project, locates tests in `./tests` and uses `http://localhost:8080` as the base URL. It does not start the application automatically.

## Implemented tests

| Test file | Coverage |
| --- | --- |
| [homepage.spec.js](../go/tests/e2e/tests/homepage.spec.js) | Opens the homepage and verifies its title and the visibility of the search input and button. |
| [search.spec.js](../go/tests/e2e/tests/search.spec.js) | Searches for `JavaScript` and verifies that the URL contains the query and that the input retains its value. |
| [auth.spec.js](../go/tests/e2e/tests/auth.spec.js) | Registers a test user with a timestamp-based username, verifies redirection to the login page, logs in, checks that the username appears in the navigation, logs out and verifies that the login link is visible again. |

The search test verifies the browser interaction, not the correctness of returned search results. The authentication test verifies the visible login and logout behaviour, but does not directly inspect stored password hashes or session records.

## Test environment

The E2E tests use a separate PostgreSQL 18 database rather than production data. The previous SQLite test setup was replaced as part of the [PostgreSQL migration](postgresql-migration.md).

The test database is initialized using:

- [`go/migrations/001_initial_schema.sql`](../go/migrations/001_initial_schema.sql): creates the `users`, `pages` and `sessions` tables.
- [`scripts/smoke-seed.sql`](../scripts/smoke-seed.sql): inserts a sample page for testing.

The Go application connects to the database through the `DATABASE_URL` environment variable. The authentication test creates database records, so it must not be run against the production database.

## Historical SQLite test environment

Before the PostgreSQL migration, the E2E tests ran against a separate SQLite database. This section documents the former setup for historical reference; it is not a guide to running the current application.

- The local test database was located at `go/tests/e2e/test.db` and was documented as excluded from Git.
- The database schema was initialized using the former `scripts/smoke-schema.sql` script.
- The application selected the test database using the `DB_PATH` environment variable. The previous local instructions set `DB_PATH` to `tests/e2e/test.db` when starting the application from the `go/` directory.
- The original GitHub Actions workflow created a temporary SQLite database, started the application against it and ran the Chromium tests. This isolated test records from production data.

The development logs record a concurrency issue when two Playwright workers attempted to write to SQLite at the same time. SQLite allows only one writer at a time. The recorded fix added `busy_timeout(5000)` and `journal_mode(WAL)` pragmas to the SQLite connection in `main.go`. The busy timeout allowed a write to wait for a lock, while Write-Ahead Logging (WAL) improved reader/writer concurrency without enabling multiple simultaneous writers. The same historical fix also called `db.SetMaxOpenConns(1)` in `main.go`, limiting the Go `database/sql` connection pool to one open database connection. This serialized database access through that pool. The logs describe these changes as a fix; no separate concurrency test results are documented here.

The PostgreSQL migration replaced the SQLite connection and file-based test database with a PostgreSQL service, `DATABASE_URL`, the current SQL schema and seed scripts. The former SQLite settings are no longer used by the current Go application or E2E workflow.

## Running tests locally

Prerequisites: Go (version specified in [`go/go.mod`](../go/go.mod)), Node.js and npm, PostgreSQL 18, and access to a dedicated local test database. The CI workflow uses Node.js 22.

Create an empty test database and configure `DATABASE_URL` in the local shell to point to it, using a local test account with permission to initialize the schema and run the application. Do not use production credentials or a database containing real user data.

With the PostgreSQL client `psql` installed, run the following from the repository root in PowerShell. These initialization commands are intended for an empty test database and should not be repeated against an already initialized database.

```powershell
psql $env:DATABASE_URL -v ON_ERROR_STOP=1 --single-transaction -f go/migrations/001_initial_schema.sql
psql $env:DATABASE_URL -v ON_ERROR_STOP=1 --single-transaction -f scripts/smoke-seed.sql
```

Check that both commands succeed before starting the application in the same terminal:

```powershell
cd go
go run ./cmd/maxi-knows
```

Leave the application running. In another terminal, navigate from the repository root to the E2E directory and install the dependencies and browser:

```bash
cd go/tests/e2e
npm ci --ignore-scripts
npx playwright install chromium
```

Run the tests:

```bash
npx playwright test --project=chromium
```

Optional modes:

```bash
npx playwright test --headed --project=chromium
npx playwright test --ui
```

Local test records remain in the test database unless it is cleaned up separately. The production VM is not required for local testing.

## GitHub Actions

The [Playwright E2E workflow](../.github/workflows/playwright.yml) runs on pull requests targeting `main` and pushes to `main`.

The workflow:

1. Starts a temporary PostgreSQL 18 service with a database health check.
2. Checks out the repository and installs Go and Node.js.
3. Installs npm dependencies and Chromium, including its system dependencies.
4. Initializes the test database using the version-controlled schema and seed scripts.
5. Starts the Go application directly on the runner using the test database.
6. Waits for the `/about` endpoint to respond successfully before running the tests.
7. Runs the Chromium test suite and attempts to upload the Playwright report as an artifact with a retention period of seven days.
8. Prints the Go application logs if the job fails.

The test database is temporary and isolated from production. The workflow does not connect to the Azure VM.

### Security and reproducibility

Following security findings during the project, the workflow uses `npm ci --ignore-scripts` to prevent dependency lifecycle scripts from running during installation. It also invokes the locally installed Playwright executable instead of using `npx` in CI. The workflow expects `go/tests/e2e/package-lock.json` for dependency installation and caching.

### Relationship to CI/CD

Playwright runs as a separate workflow from [Go CI](../.github/workflows/ci.yml). The image publication job does not depend on the Playwright workflow, and [Go CD](../.github/workflows/deployment.yml) is triggered by successful Go CI runs following pushes to `main`.

Consequently, a failed E2E workflow does not directly prevent image publication or deployment. Whether it prevents a pull request from being merged depends on the configured GitHub rulesets and required status checks.

See [CI/CD](ci-cd.md) for the deployment pipeline and [Software quality](software-quality.md) for the quality tools.

## Verification status

Project records report that all three tests passed locally under the earlier SQLite setup and that Playwright passed in GitHub Actions during the PostgreSQL migration. These are previously recorded results, not a new verification of the final repository revision.

The workflow attempts to upload `playwright-report/`, but neither the checked-in Playwright configuration nor the test command explicitly enables the HTML reporter. The upload step also ignores missing files. An HTML report is therefore not guaranteed to be generated or uploaded by the current workflow.

## Limitations and future improvements

- Only Chromium and three selected user flows are covered.
- The search test does not assert returned results. The current seed page does not contain `JavaScript`, so the test can pass without finding a matching page.
- Invalid credentials, duplicate registrations, forced password changes and session expiration are not covered by the current E2E suite.
- The tests run against a local HTTP application rather than the production HTTPS, Nginx and Docker Compose setup.
- Future improvements could include result assertions using matching test data, additional authentication scenarios, other browsers, explicit HTML report generation and making E2E success a prerequisite for image publication.

These improvements are not part of the implemented test suite.

## References

- [Playwright documentation](https://playwright.dev/docs/intro)
- [Course E2E testing example](https://github.com/who-knows-inc/whoknows_variations/tree/end-to-end_testing)
