# Choices and Challenges

This document records the technical decisions, challenges, trade-offs and lessons from the Maxi Knows project, from the legacy Python application to the final Go and PostgreSQL implementation.

- **Historical** describes an earlier implementation or an observation made during development, not the current configuration.
- **Final implementation** describes the final repository configuration. Service availability depends on the operational status of the Azure VM.
- **Unconfirmed** identifies questions that the available project records do not resolve. Technical advantages are distinguished from documented reasons for decisions.

Detailed instructions are maintained in the linked documentation. This document preserves the reasoning and experience behind the system rather than serving as a deployment guide.

## 1. Architecture and repository

### Rewrite the legacy application in Go

**Decision.** The inherited application used Python 2, Flask, Jinja and SQLite. Go and Ruby were considered, as were Go's standard HTTP library and a router such as Gorilla. Before starting the rewrite, a separate Go prototype (`go-sqlite-setup`) used the `whoknows` module, a SQLite driver, `init_db.go` for table creation and `queries.go` for users and page searches. It helped the group explore Go syntax and database access compared with Python.

The final application uses `net/http` and `html/template` without a web framework. It also uses external libraries for database access, password hashing and monitoring; it is not exclusively standard-library code. The earlier notes did not establish the reasons for the language, router or original SQLite driver choices. The report draft records expected wider industry adoption as a reason for choosing Go over Ruby and limiting dependencies as an advantage of the standard library. The specific comparison with Gorilla and the choice of SQLite driver remain undocumented.

### One monorepo

**Decision and restructuring.** A monorepo and multiple repositories were considered. The group chose one repository so the legacy implementation, rewrite and documentation could be accessed together. Transparency and the possibility of folder-specific pipelines were also discussed in class.

Initially, `src/` and `go/` did not clearly distinguish old and new implementations. The project was reorganized into `legacy-python/`, `go/`, `data/` and `docs/`. The Go application was later divided into packages by responsibility (see section 6).

The final deployment remains a monolith. This avoids separate application services and their communication and deployment overhead, but does not allow individual application components to scale independently.

### Separate runtime data from source code

**Historical decision.** Multiple SQLite files existed alongside the source code, making it difficult to identify the actual database. A single `data/` directory was introduced and database files were intended to remain outside Git. The container used `./data:/app/data` and the `DB_PATH` environment variable, with `../data/whoknows.db` as the earlier default. Tests used a separate database initialized from `scripts/smoke-schema.sql`.

**Final implementation.** PostgreSQL replaces the SQLite file and `DB_PATH`; `DATABASE_URL` specifies the connection. Persistent PostgreSQL storage is provided by a Docker volume. The old reasons for separating runtime data from source code still apply. The reasons for retaining SQLite until the later course migration task were not explicitly recorded.

See [System Architecture](system-architecture.md), [Project Structure](project-structure.md) and [PostgreSQL Migration](postgresql-migration.md).

## 2. Workflow and collaboration

### GitHub Flow

**Decision.** GitHub Flow was chosen over Git Flow because it fits the team's size and avoids permanent `develop` and `release` branches. The intention is to keep `main` deployable: create a purpose-specific branch, commit and push changes, open a pull request, review and merge, then delete the branch. Separate branches protect the main version from unfinished work and allow parallel tasks such as authentication, weather and linting.

Some branches remained open long enough to fall behind `main`. This increased integration and merge-conflict risks. Short-lived branches, smaller changes and communication about overlapping work are important. Mandatory II also records reluctance to delete some merged branches, limited release notes, and that automated checks made merges more time-consuming, particularly for small changes.

### Branch names, commits and templates

**Decision.** Branch names use `<contributor>-<type>-<topic>`; commit messages use types such as `feat`, `fix`, `style`, `test`, `refactor` and `docs`. The history also contains `ci` and inconsistent capitalization. A pull request template and issue template support the workflow, and the GitHub Project Board tracks open and completed work.

This supports the course principle of working in small batches. The reason for choosing each individual commit type was not recorded. See the [Development Guidelines](../DEVELOPMENT_GUIDELINES.md).

### Branch protection and automated checks

**Historical challenge.** Direct pushes to `main` were initially prohibited by agreement, without confirmed technical enforcement. GitHub rulesets were identified as a way to enforce this. Some earlier commit messages resembled web-editor commits, but their titles alone do not establish that they were direct pushes to `main`.

**Update.** Mandatory II records that rulesets were configured to prevent direct pushes to `main`, and tests, linting and quality checks were added to pull requests. The exact required checks, bypass permissions and active ruleset settings cannot be established from the repository snapshot. Independently of merge protection, the CI workflow gates image publication on its required jobs. Playwright remains a separate workflow (section 4).

### GitHub organization and license

**Decision.** A shared GitHub organization was created so the group could share repositories rather than depend on one personal repository and individual collaborator access.

The earlier notes say the group chose not to add a license, but the reason was not recorded. The final repository contains an [MIT license](../LICENSE) from the original project; the earlier decision should not be read as a claim that the repository is unlicensed.

### SSH configuration alias

**Convenience decision.** Developers could define a local SSH `Host` alias to avoid repeatedly typing the full connection command. On Windows, Notepad could save the file as `config.txt` rather than `config`, resulting in a hostname resolution error. `ssh -G <alias>` was useful for checking the effective configuration.

This is SSH client configuration, not a GitHub personal access token. See [SSH Access](ssh-access.md) for the documented access configuration.

## 3. Infrastructure and deployment

### Run the application as a systemd service (historical)

**Decision, superseded.** Initially the application was started manually with `go run` and stopped when the SSH session ended. A systemd unit ran a compiled executable in `/usr/local/bin` with `Restart=on-failure`, allowing startup as a service and restarts after process failure.

The original reason for selecting Azure and the original region was not recorded.

### systemd startup failure and SELinux (historical)

**Challenge.** The executable ran manually but systemd failed with `status=203/EXEC`. The binary had been built in the project directory with the SELinux file type `user_tmp_t`. The development log attributes the failure to that context. Copying the executable to `/usr/local/bin/maxi-knows` gave it the `bin_t` type and the service started successfully.

**Lesson.** A program that runs manually but fails under a service manager may have an execution-context or permission problem rather than an application bug. SELinux was later checked during HTTPS setup; the certificate mount worked without a documented policy change.

### Manual deployment process (historical)

**Superseded procedure.** Deployment originally required connecting over SSH, updating `main`, building the binary in `go/`, stopping the service, replacing the executable, restarting and checking its status:

```bash
git switch main
git pull origin main
cd go
go build -o maxi-knows ./cmd/maxi-knows
sudo systemctl stop maxi-knows
sudo cp maxi-knows /usr/local/bin/maxi-knows
sudo systemctl restart maxi-knows
systemctl status maxi-knows
```

The service had to be stopped before replacing the binary. This procedure is no longer used for the container-based deployment.

### Move from systemd to Docker Compose

**Decision and challenges.** The Go application was already built into an image in CI. The VM moved from a separately built executable to the image published in GitHub Container Registry (GHCR). Using the CI-built artifact avoids differences between a server-side build and the tested image, although the original notes did not explicitly record this as the group's reason for the cutover.

- The old systemd service still occupied port 8080. Stopping it allowed the Compose container to start.
- The SQLite database became read-only to the non-root container user (UID 10001) because `data/` was owned by the VM user. Ownership was changed with `chown -R 10001:10001 data`, rather than making it world-writable. This also affected host-side SQLite access and backup scripts.

These are historical SQLite permissions and are not instructions for PostgreSQL storage. The records do not establish whether the old service was permanently disabled, Docker startup on reboot was checked, or a full reboot test was performed.

### Domain, HTTPS and Nginx

**Decision and challenges.** Browser geolocation requires a secure context, and production session cookies use the `Secure` attribute. The domain was registered through one.com, with activation and identity verification through Punktum.dk. A records were configured for the bare domain and `www`. A Let's Encrypt certificate was obtained using Certbot in a temporary standalone container and stored outside Git.

HTTP and HTTPS ports were opened in Azure's Network Security Group and firewalld; SSH remained available. Nginx terminates TLS, redirects HTTP to HTTPS and forwards requests to internal services. The Go application's port 8080 is no longer published to the host in the final production Compose file.

The setup exposed several problems:

- DNS returned NXDOMAIN or SERVFAIL during activation and propagation. Different resolvers gave different results; the group checked A records, nameservers and domain activation.
- A standalone `nginx -t` test could not resolve the Compose service hostname. The check succeeded when run on the appropriate Compose network.
- The certificate files were readable through the read-only mount; no additional SELinux policy change was documented.

The notes record successful HTTPS access, weather/geolocation and login/logout checks during operation. These are historical observations, not current availability tests. Certificate auto-renewal was deliberately not configured because the project was expected to end before expiry. Standalone renewal would require freeing port 80. The choice of Nginx over other proxies was not explicitly documented.

The Azure VM has since been shut down. Removing any obsolete inbound rule and checking domain auto-renewal remain administrative items whose completion is not established by the repository. See [HTTPS and Domain](https-and-domain.md).

### Fail2ban

**Decision.** SSH logs showed automated attempts using invalid usernames. Fail2ban was installed on the AlmaLinux host alongside firewalld to temporarily block addresses after repeated SSH authentication failures. The documented SSH jail uses five failures within ten minutes and a one-hour ban. No controlled ban test or quantified reduction in attacks is established by the available records. See [Fail2ban](fail2ban.md).

### Azure VM replacement (Spain Central to France Central)

**Historical infrastructure change.** The original Azure VM in Spain Central was replaced by a VM in France Central, both using AlmaLinux. The new host required a database restore and a review of host-specific settings, including firewall rules and scheduled backup scripts.

The SQLite database was transferred via SCP, the service stopped, integrity checked (`PRAGMA integrity_check` returned `ok`), the database replaced, and the service restarted and checked in the journal. Startup succeeded, but final functional testing was still outstanding at that point.

Mandatory II reports an earlier VM outage caused by exhausted Azure credits and describes budget alerts configured on the new VM. This provides context for the replacement; the exact reasons for the region change and original Azure selection are not documented.

### Feature branch deployed to the VM (historical)

**Challenge.** During weather development a feature branch apparently ended up on the VM, contrary to the intended `main`-only deployment. The exact earlier deployment mechanism responsible was not established.

**Update.** Image publication is restricted to successful pushes to `main`, and CD checks out the trusted `main` branch and pulls the image. This addresses the intended branch restriction in the workflow design; a dedicated reproduction of the original incident is not documented. The separate earlier `weather unavailable` error was suspected to involve permissions, but its root cause was not confirmed. Weather later worked through HTTPS.

### An empty SQLite database was created silently (historical)

**Challenge.** Opening a missing SQLite file created an empty database rather than failing. The real database was transferred to the VM and the empty file renamed. Later startup code rejected missing database files, created the sessions table when needed and introduced HTTP server timeouts.

**Final implementation.** The application requires `DATABASE_URL` and pings PostgreSQL before starting the server. Schema initialization is explicit rather than performed by the former SQLite startup code. The HTTP server still has timeouts. A missing or unreachable database connection is a startup error.

### Database backup strategies

**Historical decisions.** Several methods were used or configured during SQLite development:

- Manual SSH access, copying the database and downloading it via SCP, followed by a copy in the shared Google Drive.
- A daily VM-side script at 02:00 UTC using SQLite `.backup`, with an integrity check and 14-day retention. It could also be invoked before a major change.
- A weekly local PowerShell download of the latest VM backup via SCP, avoiding duplicates and retaining eight weeks of backups through Windows Task Scheduler.
- A separate local backup on Windows login, at most once per calendar day, using SSH and Python's SQLite backup API to create a snapshot. The documented script checked integrity and the existence of the `users` and `pages` tables and did not overwrite existing files.

External copies reduce dependence on a single VM. Integrity checks help identify invalid backups before recovery. It was not established that every earlier schedule continued on the replacement VM or after the SQLite ownership change.

**Final implementation.** PostgreSQL requires a different backup procedure. A PostgreSQL dump was restored into a separate test database and verified during the migration. Automatic PostgreSQL backups, retention and scheduled external copies have not been implemented. See [Backup and Restore](backup-and-restore.md).

## 4. CI/CD and testing

### Dockerize the application

**Decision.** The Dockerfile builds the Go executable in a separate build stage and uses a non-root runtime user (UID 10001). `.dockerignore` excludes environment files and SQLite database files from the build context. These choices separate source, runtime and sensitive configuration. Mandatory II identifies Docker as helping the group avoid inconsistent developer environments. The specific earlier Docker/linter conflict and its resolution were not explained in the records.

### Docker Compose and GHCR

**Decision.** Compose defines the deployment and GHCR stores the published image, so the VM does not need to compile Go code. The deployment initially contained fewer services and now defines the application, PostgreSQL, Nginx, Prometheus and Grafana. The documented advantage is a consistent image-based deployment; the choice of GHCR rather than another registry was not explicitly recorded.

### GitHub Actions CI

**Decision.** Go CI builds and tests the application and image. Testing the image catches packaging and file-path errors that a successful Go compilation alone cannot detect. Security improvements during development included `persist-credentials: false` on checkout and pinning some actions to commit SHAs in response to static analysis. Not all actions are pinned in the final workflows.

Earlier notes reported little Go test coverage. The final repository includes storage integration tests backed by PostgreSQL, race detection and vulnerability scanning in addition to linting, image builds and smoke tests. Coverage of the complete application is not established. See [CI/CD](ci-cd.md).

### golangci-lint

**Decision.** Go linting was added as part of the software-quality assignment. The dedicated workflow uses a pinned lint action. The final configuration enables `govet`, `staticcheck`, `unused`, `dupl` and the `gofmt` formatter. Mandatory II records that language-specific checks and consistent formatting were useful, while findings still required human prioritization.

### Hadolint

**Decision.** Hadolint was added to CI to analyze the Dockerfile. The final action is pinned to a commit SHA and has `failure-threshold: error`. The original trigger for adding the tool beyond the course context was not explicitly recorded. Lint findings should not be confused with a successful runtime test.

### Container security scanning with Trivy

**Decision.** Trivy was introduced to complement the
existing source code and dependency security checks
by scanning the Docker image for known vulnerabilities.

**Trade-off.** The scan reports HIGH and CRITICAL
vulnerabilities without blocking deployment. This
provides security visibility but requires findings
to be reviewed and addressed separately.

See [CI/CD](ci-cd.md).

### Deployment workflow (CD)

**Decision.** An SSH connectivity test was introduced before adding deployment logic. The final Go CD workflow is triggered by successful Go CI completion for a push to `main`; the repository does not define a manual `workflow_dispatch` trigger. It checks out trusted `main`, configures SSH using secrets and known hosts, checks the PostgreSQL readiness marker and environment file, transfers Compose, Nginx and monitoring configuration, pulls the images, starts the services and runs a production smoke test through HTTPS.

The production smoke test omits `FULL=1` to avoid registering test users in production. The workflow uses `latest`, rather than deploying an immutable image reference tied to the triggering commit. There is no automatic rollback. The reasons for selecting SSH-based deployment over other methods were not recorded. The workflow definition alone does not establish current deployment status or service availability.

### Smoke testing

**Decision.** A single HTTP-level smoke script can act as a CI gate and a post-deployment check. It checks pages, search and weather/location; `FULL=1` additionally exercises registration, login and logout, including invalidation of the old session. The earlier SQLite version used `scripts/smoke-schema.sql`; the final CI uses the PostgreSQL schema and seed data. The production variant avoids creating test accounts.

Historical quality fixes included `[[` in shell checks, replacing world-writable SQLite permissions with ownership matching UID 10001, and documenting legacy MD5 verification with `NOSONAR`.

### Playwright end-to-end testing

**Decision.** Playwright with Chromium was adapted from the course's Flask example to the Go application. The tests cover the homepage, search interaction and registration/login/logout in a browser. The original separate SQLite database and `DB_PATH` have been replaced by a temporary PostgreSQL database in CI.

SQLite concurrent writes caused failures when two workers ran together. The development log records the use of `busy_timeout(5000)`, WAL mode and `db.SetMaxOpenConns(1)` to address this in the former SQLite implementation. These settings are not the current PostgreSQL configuration.

The workflow also incorporated security recommendations for dependency installation. It attempts to upload a report, but the final reporter configuration does not guarantee an HTML report. The search test checks the interaction rather than verifying that a matching result is returned. The separate workflow does not directly gate image publication or CD.

A browser test checks forms, redirects and cookies at a different layer from a fast HTTP smoke test. This is a technical distinction; the original decision notes did not explicitly explain why both were selected. See [Playwright E2E Testing](playwright-e2e-testing.md).

## 5. Security and authentication

### Replace MD5 password hashing with bcrypt

**Decision.** SonarCloud identified MD5 password storage as a security risk. Existing simulation users already had MD5 hashes, so removing compatibility immediately would prevent them from logging in. The group chose gradual migration: new passwords use bcrypt; a successful login with a matching legacy MD5 hash replaces that stored hash with bcrypt.

The final `internal/auth/password.go` uses constant-time comparison for legacy hashes and a `NOSONAR` comment explaining the compatibility path. Users who never log in can retain weak hashes. Removing that path requires a plan for those users. The final application also supports required password changes for flagged accounts; this is separate from the automatic hash upgrade.

### Remove destructive database initialization (historical)

**Challenge.** The original `init_db.go` contained `DROP TABLE IF EXISTS users` and a hardcoded admin account with an MD5 hash. Reinitialization could delete users. The drop statement and hardcoded account were removed, and SQLite initialization used `CREATE TABLE IF NOT EXISTS`. Accounts were created through registration instead. The former Go initialization command has since been replaced by the PostgreSQL schema and migration process.

### Session-based authentication

**Challenge.** Earlier Postman checks showed valid status codes for authentication but no `Set-Cookie` header and no real session invalidation. The Go rewrite initially had no way to display a logged-in user or end their session.

**Decision.** Database-backed sessions restored the legacy application's login-state behaviour. A random token is issued to the browser, and only its SHA-256 hash is stored with the user and expiry in the database. Cookies use `HttpOnly`, `SameSite=Lax`, a 24-hour lifetime and `Secure` in production. Logout was changed from GET to POST, deletes the database session and clears the cookie. Cross-origin protection was added. The notes do not document a comparison with signed or stateless tokens.

**Historical challenges and checks:**

- A function was placed in the wrong `session.go` and a missing closing brace caused compilation errors; these were corrected.
- Login failed with HTTP 500 (`Could not save session`) on a clean SQLite database because the sessions table had only been created manually in some environments. Startup initialization was added at that stage.
- Switching logout from a link to a form disrupted the navigation layout until CSS was adjusted.
- Postman, DataGrip and browser checks were used. A logout reduced the number of sessions in the test SQLite database from three to two. A foreign-origin request returned HTTP 403 after the server was restarted; the first attempt had returned HTTP 303.

**Final implementation.** Sessions are stored in PostgreSQL. The schema defines the sessions table, and the Go application no longer relies on creating the SQLite table at startup. The full smoke test and Playwright cover authentication behaviour; dedicated Go tests for all session and password-reset cases are not established by the final test files. The earlier API documentation also needed updating after the logout method changed (see Swaggo below).

See [Authentication](authentication.md).

## 6. Legacy code and software quality

### Modernize Python 2 to Python 3 before rewriting (historical)

**Decision and challenge.** The legacy application needed to run so it could serve as a reference. Older pinned dependencies (`Flask==0.5`, `Jinja2==2.4`, `Werkzeug==0.6.1`, `setuptools==44.1.1`) caused installation problems in a modern Python environment. The pins were removed after course guidance.

Python 3.14 no longer included `lib2to3`, so `2to3` could not be used there. Python 3.12 was installed with `uv`, and the virtual environment recreated. The conversion updated print syntax and an obsolete `__future__` import. The resulting `.bak` file and `backup_files/` were historically intended to be ignored. This is not a claim about the final `.gitignore`, which is not included in the repository export.

**Trade-off.** Unpinning dependencies helped run the reference application but reduced reproducibility. The legacy Python implementation is no longer deployed; Go removes the production dependency on Python 2.

### Clean up legacy scripts and line endings (historical)

**Challenge.** The Makefile and `run_forever.sh` referenced Python 2. ShellCheck reported an unquoted path, an unused `TMP` variable and exit-code handling that could lose the real exit status. Windows CRLF line endings also caused problems for shell scripts on Linux.

**Outcome.** The scripts were changed to Python 3, paths quoted and the exit code saved immediately using `exit_code=$?`. The earlier notes report that ShellCheck no longer reported issues. They also document `.gitattributes` rules `*.sh text eol=lf` and `Makefile text eol=lf` to make scripts consistent across developer environments. The final export does not contain `.gitattributes`, so continued enforcement is unconfirmed.

### Legacy tests were not fixed (historical)

**Decision to defer.** `app_tests.py` failed during `tearDown()` because `unlink()` was called on a temporary file object. A cleanup failure does not itself establish that login, registration or search functionality failed. The problem was documented rather than fixed as part of the legacy upgrade assignment. The Go rewrite uses new storage integration, smoke and browser tests rather than a direct port of the legacy tests.

### Software quality tools

**Decision.** SonarCloud, Qlty (Code Climate) and golangci-lint were adopted. CodeRabbit and DeepSource were considered but not selected because of time, the existing volume of checks and the effort of setting up trials. Mandatory II also records both the potential usefulness and the risk of AI-generated reviews.

Legacy SonarCloud findings were deprioritized or marked as false positives because the Python implementation was no longer used, not necessarily because the findings were technically incorrect. The tools prompted changes to password storage, form labels, package structure, some action pins and historical shell/permission handling.

Mandatory II records historical estimates of technical debt falling from 8.7% to 2.01%, with six hours of estimated remediation time, SonarQube ratings of A for security, reliability and maintainability and 0% detected duplication. Qlty rated security F at the same reported stage. The group questioned the accuracy of remediation estimates, found Qlty's findings harder to prioritize, and noted that reducing a complexity score does not necessarily improve readability. These are historical tool reports, not current measured ratings or a security guarantee.

See [Software Quality](software-quality.md).

### Refactor the storage package (`main redeclared`)

**Historical challenge.** `init_db.go` and `queries.go` were standalone programs in the same `internal/storage` directory, each declaring `func main()`. They ran separately, but Qlty identified `main redeclared in this block` when the package was considered as a whole.

The directory became `package storage`, initialization became `InitDB(db *sql.DB)`, and `go/cmd/init-db/main.go` opened the database and called it. `queries.go` was retained for query consolidation. The development log reports successful local compilation/tests and resolution of the original Qlty error. Two remaining import/type-check warnings involving `internal/storage` and `modernc.org/sqlite` were suspected to be related to Qlty's environment; their root cause was not established.

**Final implementation.** The storage package remains, but the standalone SQLite initialization command and driver have been superseded by PostgreSQL and SQL migration files. The lesson remains: `cmd/` contains runnable entry points, while `internal/` contains reusable application packages.

### Split main.go into packages

**Decision and challenge.** The original Go `main.go` had grown to approximately 500 lines, mixing handlers, SQL, caches and external requests. Logic was separated into `internal/geo`, `internal/auth`, `internal/storage` and `internal/handlers`; monitoring was added later. Duplicate cache logic was consolidated. The entry point now sets up the database, middleware and HTTP server.

Historical bugs discovered in the refactoring included:

- Shared `err` state across concurrent handlers, due to assignment with `err =` instead of local declaration with `err :=`.
- A race condition during duplicate registrations, addressed by returning a defined user-exists error rather than relying only on a preliminary lookup.
- Non-constant-time legacy MD5 comparison, replaced with constant-time comparison.

The development notes also identified incomplete server-side error logging and templates parsed on every request. The final implementation logs some errors, but error reporting remains uneven; template parsing at startup or embedding templates are possible improvements, not implemented changes. Refactoring served as an opportunity for code review as well as reorganizing responsibilities.

### Add accessible form labels

**Decision.** SonarCloud identified inputs without corresponding labels in login, registration and search templates. Labels linked through `for` and `id` were added; existing `name` attributes were retained so the backend received the same form fields. This addressed accessibility without changing the authentication or search API.

## 7. Features, API and monitoring

### Weather and location services

**Decision and challenge.** The course consumer report assignment required a weather feature backed by an external API. `GET /api/weather` uses Open-Meteo and caches responses for 15 minutes. `GET /api/location` uses Nominatim reverse geocoding and caches responses for 24 hours. Coordinates are rounded to two decimals and responses indicate cache hits or misses through `X-Cache`.

Rounding enables nearby coordinates to share cache entries, reducing external requests. The exact reasons for selecting these providers, cache durations and rounding precision were not recorded. Early development notes also describe uncertainty about the assignment's completion criteria and an unresolved weather failure on the VM. HTTPS later enabled browser geolocation, and the geo package consolidated the cache, client, coordinates and service code.

### Swaggo API documentation (historical)

**Decision, later reversed.** Swaggo was used to generate `swagger.json` and `swagger.yaml` from handler annotations. The specification covered search, login, registration, logout, weather and location. Generating it from code made comparison with the course specification possible. The generated format was Swagger 2.0 rather than OpenAPI 3.x.

The files were later removed as redundant, and Mandatory II records retaining a branch for regenerating the specification. The earlier specification had described GET logout and no server-side sessions, whereas the implementation later used POST and database-backed sessions. The notes do not establish whether this drift was the reason for removal. A replacement specification in the final main branch is not documented.

### Postman availability monitoring

**Decision and challenges.** A monitor checked `GET /api/search?q=JavaScript` hourly for HTTP 200 and a non-empty response body. A separate collection was created because the monitor setup required tests for all endpoints in the selected collection. Sharing the monitor link required a paid plan at the time. The documented free allowance was about 1,000 requests per month; hourly checks use about 720 in a 30-day month. These limits are historical observations, not current Postman pricing or plan details.

Whether to use one shared monitor or multiple individual monitors was discussed. The final ownership, target URL and continued operation after VM replacement and shutdown are not established. The monitor checks availability and a non-empty body, not the relevance of search results.

### Monitoring observations and lessons

Mandatory II reports that Postman detected an outage when the first Azure VM ran out of credits. This showed that availability alerts are reactive. Budget alerts at 25%, 50%, 75% and 100% were subsequently configured to help detect the financial risk before another outage. The group also experienced insufficient VM RAM.

Prometheus and Grafana were added to observe application performance and user behaviour. During a historical measurement period, the group reported 5,690 registered users, 327 users with valid sessions and over 50,000 HTTP responses. Many searches returned zero results despite short response times and low application CPU usage. This prompted interest in improving search results through crawling, rather than treating availability alone as evidence of user value. The figures are historical observations, not final user totals or present measurements.

Suggested improvements included daily metrics, the proportion of zero-result searches, and monitoring of host CPU, RAM, disk and Azure costs. These are distinct from the existing application metrics. See [Monitoring](monitoring.md).

### Search logging, crawling and scraping

### Search logging, crawling and scraping

**Challenge.** Monitoring revealed that many searches returned zero results despite the application being available and responsive.

The initial crawler implementation did not sufficiently address the problem. Exact substring matching and limited article discovery made it difficult to handle more complex search queries.

**Decision.** Structured search logging was introduced
to identify frequently unsuccessful search terms.

Wikipedia's OpenSearch API was subsequently replaced with the MediaWiki Search API to improve article discovery. Colly is used to extract article content for the PostgreSQL database.

The application retains case-insensitive substring matching and adds PostgreSQL full-text search as a fallback, with greater weight assigned to article titles.

The web search, API search and crawler share the same search logic to reduce duplication.

The crawler runs separately from the main application as a temporary Docker container, triggered by a cron job.
This avoids introducing external scraping requests directly into the application's HTTP request handling.

**Trade-offs.** PostgreSQL full-text search allows us to improve search functionality without introducing a separate search engine or additional infrastructure.

Partial matches may return less relevant results, and search performance may be affected as the dataset grows.

Batch limits, request delays, resource limits, file locking and Retry-After handling reduce the impact on production infrastructure and external services.

However, the solution depends on Wikipedia availability and HTML structure. Search logging also introduces privacy considerations.

**Lesson.** Monitoring should not only measure technical availability but also help identify opportunities to improve user value.

The initial implementation demonstrates how monitoring can guide further development through an iterative feedback loop.

Subsequent measurements are needed to determine whether the improvements reduce zero-result searches while maintaining relevant results and acceptable response times.

See [Logging](logging.md) and
[Crawling and scraping](crawling-and-scraping.md).

## 8. PostgreSQL migration and indexing

### Upgrade the database

**Decision and challenge.** The course database upgrade task led to replacing SQLite with PostgreSQL 18. PostgreSQL provides client-server access and distinct database roles. The final application connects via `database/sql` and pgx. The documented production setup separates the application role from the administrative role; the actual role grants on the shut-down VM cannot be rechecked from the repository.

The migration was rehearsed locally, including a separate dry run of the export/import scripts. Production writes were stopped before export. CSV data was imported in a transaction; row counts and values were compared, and the identity sequence was adjusted. The recorded production results were 6,360 users, 51 pages and 4,882 sessions, with no reported discrepancies. The initial local rehearsal involved 2,163 users, 51 pages and 789 sessions. The next production user ID was set to 6364 according to the development log. These are documented historical results, not a new verification run.

The schema is versioned, but schema changes are not automatically applied by CD. Recovery requires PostgreSQL backups and a coordinated restore. The retained SQLite backup and earlier image are not a safe automatic rollback once PostgreSQL has accepted new writes. See [PostgreSQL Migration](postgresql-migration.md).

### SQLite indexing experiment (historical)

A language index was evaluated with the SQLite query planner. It could be used for the search query, but the dataset's language distribution limited its expected usefulness. No experimental index was deployed and no execution-time benchmark was performed. These results do not establish PostgreSQL performance. See [Database Indexing](database-indexing.md).

## 9. Remaining questions, limitations and lessons

The following points retain the unresolved questions from the earlier decision log and distinguish them from completed work. They are not new commitments or features.

| Area | Remaining question or limitation |
| --- | --- |
| Language and framework | The report draft gives a reason for Go over Ruby; the detailed standard-library versus Gorilla comparison and original SQLite driver selection remain undocumented. |
| GitHub protection | Rulesets against direct pushes were documented; exact required checks, bypass settings and historical direct pushes are unconfirmed. |
| Deployment incident | Main-only publication and trusted checkout address the design issue; the earlier feature-branch incident was not independently reproduced. |
| Weather | The old VM error's root cause and the choice of external providers/cache settings remain unconfirmed. |
| Backups | Continued operation of earlier SQLite jobs was not established. Automatic PostgreSQL backups, retention and a complete rollback rehearsal remain outstanding. |
| Host startup | Disabling the old service, enabling Docker at boot and full reboot verification were not established in the available records. |
| Password compatibility | Retiring legacy MD5 verification needs a plan for users who never upgraded. |
| API specification | The reason Swaggo was considered redundant and the location of a replacement specification remain unconfirmed. |
| Postman | Final monitor ownership, target and shutdown status are not established. |
| Infrastructure choices | Exact reasons for Azure, the region change, GHCR over another registry, Nginx over another proxy and SSH-based deployment remain undocumented. The inherited MIT license is present. |
| Testing | Smoke tests and Playwright serve different test layers; original selection reasoning was incomplete. Playwright does not directly gate CD, and the final run results were not verified in this review. |
| Maintenance | Template parsing and uneven logging remain improvement opportunities. Go storage integration tests now exist, superseding the earlier absence of Go tests; full coverage is not established. |
| Infrastructure lifecycle | The status of obsolete Azure inbound rules, other cloud resources, the CD workflow and domain auto-renewal requires separate verification. |

A single VM was used for all production services; there is no independent failover environment in the final Compose configuration. Immutable image references, automated rollback, automated schema coordination and recovery tests would improve reproducibility and resilience. If the deployment is resumed, certificate renewal and performance testing should also be revisited.

The earlier open issues concerning missing SQLite files, basic login/logout sessions, adding linting, introducing SQLite backups and automatic CD were addressed during development, although the SQLite solutions have since been superseded. The records do not establish that every operational follow-up was completed.

See also the [Service Level Agreement](sla.md) and [CI/CD](ci-cd.md). The SLA describes the agreed service objectives, not a guarantee of availability after shutdown.
