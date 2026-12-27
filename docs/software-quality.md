# Software Quality

Maxi Knows uses static code analysis, linting, vulnerability scanning and automated tests to identify problems in the Go application and its deployment configuration. These tools complement code review and functional testing.

## Quality tools

| Tool | Purpose | Configuration or integration |
| --- | --- | --- |
| SonarQube Cloud (SonarCloud) | Security, reliability and maintainability findings | External repository integration |
| Qlty (formerly Code Climate) | Maintainability and code quality findings | External repository integration |
| golangci-lint | Static analysis and formatting checks for Go | Go CI and the separate Go Lint workflow |
| Hadolint | Dockerfile linting | Go CI |
| govulncheck | Known vulnerabilities in Go code and dependencies, with reachability analysis | Go CI |
| Go race detector | Data races during test execution | Go CI |

The repository links to the [SonarCloud project](https://sonarcloud.io/summary/new_code?id=maxiknows_maxi-knows) and [Qlty project](https://qlty.sh/gh/maxiknows/projects/maxi-knows) through quality badges in the [README](../README.md). Their current results, external settings and required GitHub status checks must be checked in the respective services. Neither SonarCloud nor Qlty has a dedicated workflow in the current repository snapshot.

## Automated checks

The [Go CI workflow](../.github/workflows/ci.yml) runs on pull requests targeting `main` and pushes to `main`. It initializes a separate PostgreSQL test database, runs Go tests with race detection, runs golangci-lint and govulncheck, and builds the application. Hadolint checks the Dockerfile in a separate job with an error-level failure threshold.

The [Go Lint workflow](../.github/workflows/lint.yml) also runs golangci-lint on pushes and pull requests. Both linting steps use the same [configuration](../.github/linters/.golangci.yml).

### Go linting configuration

| Enabled check | Purpose |
| --- | --- |
| `govet` | Suspicious Go constructs and likely mistakes |
| `staticcheck` | Static analysis for bugs and other problematic patterns |
| `unused` | Unused declarations |
| `dupl` | Duplicated code |
| `gofmt` | Standard Go formatting |

The first four are enabled linters; `gofmt` is configured as a formatter.

### Running checks locally

From the repository root, enter the Go module directory:

```bash
cd go
golangci-lint run --config ../.github/linters/.golangci.yml
```

This requires golangci-lint to be installed. CI uses version 2.14.0.

The vulnerability check can be run with:

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

To run the same Go test command as CI:

```bash
go test -race -count=1 ./...
```

Before running the tests, initialize a separate PostgreSQL database named `maxiknows_test` with the [database schema](../go/migrations/001_initial_schema.sql) and set `TEST_DATABASE_URL` to its connection URL. The storage tests truncate the `users` and `sessions` tables in this test database. Never point them at production data. Race detection also requires a supported platform and C toolchain.

See [PostgreSQL Migration](postgresql-migration.md#local-development) and [CI/CD](ci-cd.md) for the database and pipeline setup.

## Improvements made during development

### Password security

SonarCloud identified MD5 password hashing as a security risk. Password storage was changed to bcrypt. Existing MD5 hashes are upgraded to bcrypt after a successful login, allowing existing users to retain their login details.

The remaining MD5 verification in [password.go](../go/internal/auth/password.go) is marked with a `NOSONAR` comment explaining its limited purpose. This is a deliberate compatibility measure, not a claim that MD5 is secure. Accounts that never log in can retain their old hashes.

See [Authentication](authentication.md) for the current implementation.

### Accessibility

SonarCloud identified input fields without associated labels. Labels were added to the [login](../go/templates/login.html), [registration](../go/templates/register.html) and [search](../go/templates/search.html) templates using matching `for` and `id` attributes. This helps assistive technologies identify the purpose of each field without changing the submitted form field names.

### Go package structure

Qlty identified a `main redeclared in this block` error when two earlier database-related programs were placed in the same Go package. The storage code was separated from executable entry points. The current structure keeps the application's entry point in `go/cmd/maxi-knows/` and reusable application code under `go/internal/`.

The old SQLite initialization program has since been removed. PostgreSQL schema creation is now handled through version-controlled SQL files rather than the previous Go initialization code.

### Workflow security and dependency checks

Several workflow security recommendations were addressed during development:

- Selected third-party GitHub Actions are pinned to full commit SHAs, including Docker build actions and the golangci-lint action. Not every action is pinned this way.
- Checkout credentials are not persisted in the Go CI checkout steps.
- The Playwright workflow installs dependencies using `npm ci --ignore-scripts` and runs the locally installed Playwright executable instead of `npx`.
- Go was updated to version 1.27.4 after govulncheck reported vulnerabilities. This does not guarantee that the current dependencies are free of known or unknown vulnerabilities.

The current configuration can be found in the [GitHub Actions workflows](../.github/workflows/) and [Go module](../go/go.mod).

## Historical quality measurements and experience

The following results were recorded in Mandatory II during development. They are historical tool assessments, not measurements of the final repository revision or the current status of the external services.

| Metric | Recorded result |
| --- | --- |
| Estimated technical debt (Qlty) | Decreased from approximately 8.7% to 2.01% |
| Estimated remediation time (Qlty) | Six hours |
| SonarQube security rating | A |
| SonarQube reliability rating | A |
| SonarQube maintainability rating | A |
| SonarQube detected code duplication | 0% |
| Qlty security rating | F |

The technical debt estimate decreased by approximately 6.69 percentage points. The group questioned the accuracy of the remediation time estimate because investigating, evaluating and testing a proposed fix also takes time. These figures do not establish that the remaining work would actually take six hours.

### Experience with SonarQube and Qlty

SonarQube reported many findings in the legacy Python application and identified actionable security and accessibility issues in the Go rewrite. Qlty reported considerably more issues. Although many pull request findings were quick to resolve, its longer analysis time and the difficulty of judging their relevance made it more time-consuming to use.

The contrast between SonarQube's A security rating and Qlty's F security rating illustrates that the tools evaluate the same project differently. Neither rating alone establishes the security of the system, and the reported difference does not establish which tool was more accurate.

At the time of Mandatory II, outstanding findings included actions not pinned to commit SHAs, vulnerabilities in the Go standard library and functions with high complexity scores. Some were deferred because of time constraints. The group also questioned whether splitting a function solely to lower its complexity score would actually make the code easier to understand. Go was subsequently upgraded as described above; the complete outstanding findings have not been reverified against the final revision.

### Experience with golangci-lint

The group considered golangci-lint useful because its checks are specific to Go. Fixes related to formatting and Go conventions helped make the code more consistent across contributors. The group generally agreed with its findings, but found that severity did not always reflect a finding's relevance to the project. Having more automated checks did not necessarily make prioritisation easier; human judgement remained necessary.

### Tools considered but not adopted

CodeRabbit and DeepSource were considered but not configured. The reasons recorded in Mandatory II were time constraints, the volume of checks already in use and reluctance to set up a free trial. The group considered that CodeRabbit's AI-assisted reviews might add another perspective, while recognising that automated AI reviews could misunderstand the code or suggest incorrect fixes. No evaluation of their actual results was performed as part of this comparison.

For the broader history of these decisions and the earlier storage refactoring, see [Choices and Challenges](choices-and-challenges.md).

## Technical debt and limitations

The repository still contains the original Python application in `legacy-python/`. Many SonarCloud findings in that code were marked as false positives rather than fixed during development because the Python application was no longer used, not necessarily because the findings were technically incorrect. This was a prioritisation decision, not evidence that the legacy code was free of problems. The active application is the Go version. The current external analysis settings and outstanding findings should be checked directly in SonarCloud and Qlty.

Quality findings need to be evaluated against the actual code and its purpose. A warning can identify a real security issue, a maintainability problem or a deliberate compatibility decision. A passing quality gate or a good maintainability rating does not prove that the application is secure or correct.

Static analysis does not replace tests. The project also uses PostgreSQL storage integration tests, container smoke tests and Playwright E2E tests. These cover selected behaviours rather than every possible scenario. Race detection only checks code paths exercised during execution, and govulncheck does not detect every type of security vulnerability.

## Related documentation

- [CI/CD](ci-cd.md)
- [Authentication](authentication.md)
- [Playwright E2E testing](playwright-e2e-testing.md)
- [Project structure](project-structure.md)
