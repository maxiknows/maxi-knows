# CI/CD

## Overview

Maxi Knows uses GitHub Actions to test, build, publish and deploy the Go application. The production deployment uses Docker Compose on an Azure VM. This document describes the current CI/CD configuration, including PostgreSQL, container security scanning and automated crawler deployment.

The project uses GitHub Flow: changes are developed in separate branches and submitted through pull requests to `main`. CI provides feedback before merging, while a successful Go CI run following a push to `main` triggers the deployment workflow.

## Workflows

| Workflow | File | Trigger |
| --- | --- | --- |
| Go CI | [ci.yml](../.github/workflows/ci.yml) | Pull requests to `main` and pushes to `main` |
| Go Lint | [lint.yml](../.github/workflows/lint.yml) | Pushes and pull requests |
| Container Security | [container-security.yml](../.github/workflows/container-security.yml) | Pull requests to `main` and pushes to `main` |
| Playwright E2E Tests | [playwright.yml](../.github/workflows/playwright.yml) | Pull requests to `main` and pushes to `main` |
| Go CD | [deployment.yml](../.github/workflows/deployment.yml) | Completion of Go CI for `main`; deployment runs only after a successful push-triggered CI run |

## Continuous integration

The Go CI workflow runs the following jobs:

| Job | Purpose |
| --- | --- |
| `hadolint` | Checks the Dockerfile and fails on findings at error severity. |
| `test-and-build` | Initializes PostgreSQL, runs Go tests, linting and vulnerability scanning, and builds the application. |
| `docker-build` | Builds the Docker image without publishing it. Requires `test-and-build` to succeed. |
| `smoke-test` | Builds and starts the application container with a temporary PostgreSQL database and runs smoke tests. Requires `test-and-build` to succeed. |
| `publish-image` | Builds and publishes the image to GHCR. Requires `docker-build`, `smoke-test` and `hadolint` to succeed, and only runs on pushes to `main`. |

```mermaid
flowchart TD
    A[Push to main or PR to main] --> B[test-and-build]
    A --> C[hadolint]
    B --> D[docker-build]
    B --> E[smoke-test]
    C --> F[publish-image: main pushes only]
    D --> F
    E --> F
    F --> G[Successful Go CI]
    G --> H[Go CD]
    A --> I[Playwright E2E Tests]
```

Playwright and Go Lint are separate workflows. Their results are not direct dependencies of the image publication or deployment jobs. Repository rulesets may impose additional requirements before merging; these settings are not defined in the workflow files.

### Go integration tests and code quality

The `test-and-build` job uses a temporary PostgreSQL 18 service with a dedicated database named `maxiknows_test`. The schema is initialized from [001_initial_schema.sql](../go/migrations/001_initial_schema.sql).

The workflow runs the following commands from the `go/` directory, with `TEST_DATABASE_URL` set to the test database:

```bash
go test -race -count=1 ./...
govulncheck ./...
go build -o maxi-knows ./cmd/maxi-knows
```

Race detection is enabled, and test caching is disabled. `govulncheck` is installed in the workflow before use and checks for reachable known vulnerabilities. The job also runs `golangci-lint` using the [shared linter configuration](../.github/linters/.golangci.yml). The separate Go Lint workflow runs the same linter configuration.

The four storage integration tests in [users_test.go](../go/internal/storage/users_test.go) cover user creation and retrieval, duplicate usernames, duplicate emails and missing users. They require a separate test database and truncate the `users` and `sessions` tables before each test. Never point test configuration at production data.

SonarCloud and Qlty are also connected to the repository. Their checks are not defined as jobs in the GitHub Actions workflow files.

### Smoke tests

The [smoke test script](../scripts/smoke.sh) checks HTTP responses from the running application, including pages, static files, search and weather/location endpoints.

In CI, the application container and the PostgreSQL service share a Docker network. The database is initialized using the migration schema and [smoke-seed.sql](../scripts/smoke-seed.sql). The workflow waits for `/about` to respond before running the full smoke test:

```bash
FULL=1 bash scripts/smoke.sh
```

Full mode also checks registration, login, logout, duplicate users, invalid credentials and whether an old session token becomes invalid after logout. It creates test users and must only be used in a disposable test environment.

Failures in calls to external weather and location services are reported as warnings rather than failing the entire smoke test.

### Playwright end-to-end tests

The Playwright workflow starts a separate PostgreSQL 18 test database, applies the schema and inserts seed data. It installs the JavaScript dependencies and Chromium, starts the Go application on port 8080 and runs the browser tests.

The tests cover the homepage, search form submission, and registration/login/logout. The workflow attempts to upload the HTML report as a GitHub Actions artifact with a retention period of seven days. Neither the Playwright configuration nor the test command explicitly enables the HTML reporter, and the upload step ignores missing files. Report generation and upload are therefore not guaranteed. See [Playwright end-to-end testing](playwright-e2e-testing.md).

### Container security scanning

The Container Security workflow builds the Docker image
and scans it for known vulnerabilities using Trivy.

The scan reports vulnerabilities with HIGH and CRITICAL
severity. It complements govulncheck by inspecting the
container image rather than only the Go dependencies.

The workflow uses read-only repository permissions and
pins third-party actions to specific commit SHAs.

The scan currently uses exit-code 0, meaning that detected
vulnerabilities are reported without failing the workflow.
It runs independently of the Go CI and deployment workflows.

## Container registry

The [Dockerfile](../Dockerfile) uses a multi-stage build. Both the Go application and crawler executables are compiled in the builder stage and copied into a Debian slim runtime image together with the templates and static files. Both executables run as a non-root user.

After the required Go CI jobs pass on `main`, the image is published to GitHub Container Registry (GHCR) with two tags:

- `ghcr.io/maxiknows/maxi-knows:latest`
- `ghcr.io/maxiknows/maxi-knows:sha-<commit-sha>`

The production [compose.yaml](../compose.yaml) currently uses the `latest` tag. The commit-specific tag makes individual published builds identifiable, but deployment does not currently select an immutable image digest or a commit-specific tag.

## Continuous deployment

Go CD runs after a successful Go CI workflow triggered by a push to `main`. A concurrency group prevents simultaneous production deployments. The workflow checks out `main` and performs these steps:

1. Configure SSH using GitHub Actions secrets and strict host key checking.
2. Check that the VM has a non-empty `.env.production` file and a `.postgres-migration-ready` marker.
3. Transfer `compose.yaml`, `nginx/nginx.conf`, `prometheus.yml`, `grafana/dashboard.json` and `scripts/run-crawler.sh` to the VM using SCP.
4. Write the Grafana administrator password to `.env.grafana` on the VM.
5. Validate the Docker Compose configuration, pull the images and start/update the services.
6. Validate the Nginx configuration and reload Nginx.
7. Wait for the HTTPS `/about` endpoint and run the smoke test over SSH against the deployed website.

The Compose commands used in the deployment are:

```bash
sudo -n docker compose --env-file .env.grafana --env-file .env.production config --quiet
sudo -n docker compose --env-file .env.grafana --env-file .env.production pull
sudo -n docker compose --env-file .env.grafana --env-file .env.production up -d
sudo -n docker compose --env-file .env.grafana --env-file .env.production exec -T nginx nginx -t
sudo -n docker compose --env-file .env.grafana --env-file .env.production exec -T nginx nginx -s reload
```

The production smoke test uses `https://maxi-knows.dk` without full mode, so it does not register test users or execute the authentication write tests.

The PostgreSQL readiness marker was created after the one-time migration was verified. The workflow only checks for the marker and environment file; it does not apply schema migrations or verify that the schema matches the application version. See [PostgreSQL migration](postgresql-migration.md).

### Crawler deployment

The crawler executable is distributed through the same Docker image as the main application.

The deployment workflow also transfers `scripts/run-crawler.sh` to the production VM.

The crawler is executed separately through a cron job configured on the VM. The deployment workflow does not create or update the cron job.

See [Crawling and scraping](crawling-and-scraping.md) for further details.

## Secrets and permissions

The deployment uses GitHub Actions secrets for SSH connection details, the private deployment key, trusted host keys and the Grafana administrator password. GHCR publication uses the workflow's `GITHUB_TOKEN` with package write permission.

Production database credentials are stored separately in `.env.production` on the VM. They are not passed from GitHub Actions. Both production environment files must remain private and must not be committed.

The workflows restrict token permissions where configured, disable persisted checkout credentials in Go CI and Go CD, and pin several third-party actions to specific commit SHAs. Not every action or dependency is pinned to an immutable version.

## Limitations

- The deployment targets a single VM. Container updates may briefly interrupt service.
- There is no automatic rollback step if the production smoke test fails.
- Future database schema changes require manual coordination before deployment. Automated PostgreSQL backups are not configured.
- Go CD checks out the current `main` and pulls `latest`, rather than deploying the exact commit or image digest from the triggering CI run. A newer push can therefore change which version is deployed.
- Playwright runs independently of Go CI. Passing Go CI does not by itself guarantee that Playwright has passed.
- Copying the Grafana dashboard JSON to the VM does not by itself provision or import the dashboard into Grafana.

These are properties of the repository configuration. The final migration log records a successful deployment following the PostgreSQL migration. This is a historical result, not evidence of current availability or the latest GitHub Actions run status.

## Deployment availability

The automatic deployment workflow remains dependent on the availability of the Azure VM.

If the VM is offline, CI and image publication can still complete, but deployment cannot succeed until the VM is available.

Successful CI/CD workflows do not guarantee continuous availability of the production service.
