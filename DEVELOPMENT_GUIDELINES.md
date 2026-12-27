# Development guidelines

## Branching strategy

MaxiKnows uses GitHub Flow. The `main` branch represents the deployable version of the application. Changes are developed on separate, preferably short-lived branches and integrated through pull requests.

1. Update the local `main` branch before starting new work.
2. Create a branch from `main` using the naming convention below.
3. Implement and test the changes in small, focused commits.
4. Push the branch and open a pull request targeting `main`.
5. Review the changes, check the automated checks and resolve any relevant failures or merge conflicts before merging.
6. Coordinate integration and deployment with the group.
7. Delete the feature branch after a successful merge, unless there is a specific reason to retain it.

Keep branches up to date with `main`, particularly when multiple changes affect the same parts of the application. Some larger tasks required longer-lived branches during development, which increased the risk of conflicts.

Direct pushes to `main` are not part of the agreed workflow. GitHub rulesets were configured to prevent direct pushes, according to the project's Mandatory II documentation. The repository snapshot does not contain the live ruleset configuration, so the exact required checks, review requirements and bypass permissions cannot be verified from the repository alone.

## Commit message types

Use lowercase type prefixes and a short, descriptive message explaining the change.

| Type | Purpose | Example |
| --- | --- | --- |
| `feat` | Add, adjust or remove an API or UI feature. | `feat: add password change endpoint` |
| `fix` | Correct a bug in existing functionality. | `fix: handle duplicate usernames` |
| `style` | Change code formatting or style without affecting application behaviour. | `style: format Go source files` |
| `test` | Add missing tests or correct existing tests. | `test: add user storage integration tests` |
| `refactor` | Restructure existing code or project organisation without changing functionality. | `refactor: restructure project directories` |

The original guidelines defined the five types above. The project's decision log also records `docs` for documentation changes and notes the historical use of `ci` for pipeline changes. These are useful additional prefixes; `ci` was not formally listed in the original guidelines.

| Additional type | Purpose | Example |
| --- | --- | --- |
| `docs` | Add or update documentation. | `docs: update database migration guide` |
| `ci` | Update CI/CD workflows or related automation. | `ci: add Dockerfile linting` |

Example:

```bash
git commit -m "docs: update development guidelines"
```

Keep commits focused and avoid vague messages that do not explain what changed. The prefixes are team conventions; no automated commit-message enforcement is established by the available repository configuration.

## Branch names

The original convention uses a contributor identifier, a change type and a short topic:

```text
<contributor>-<type>-<topic>
```

- Use lowercase letters.
- Separate words with hyphens (`-`).
- Use a short topic describing the work.
- Use the contributor identifier in the first position, historically a first name. The examples below use a generic identifier instead of a real name.

Examples:

```text
dev-feat-endpoints
dev-fix-login
dev-refactor-project-structure
dev-docs-update-readme
```

## Issues and pull requests

The group uses GitHub Issues and a GitHub Project board to track open and completed work. Use the existing [issue template](.github/ISSUE_TEMPLATE/custom.md) to describe the task, acceptance criteria, whether it is group work, and relevant supporting information.

Use the [pull request template](.github/PULL_REQUEST_TEMPLATE.md) to describe the changes. Its checklist asks contributors to confirm that they have tested their changes, reviewed their own code and checked that the code works as expected. Review pull requests before merging and communicate changes affecting shared infrastructure or database migrations.

## Testing and quality checks

The repository contains automated workflows for Go CI, linting, Playwright end-to-end testing and deployment. Go CI includes Go tests with race detection, linting, vulnerability scanning, application and Docker builds, Dockerfile linting and smoke tests. SonarQube Cloud and Qlty were also used for software quality analysis during the project.

Use a separate test database rather than production data when testing database changes. Follow the [PostgreSQL migration and local setup documentation](docs/postgresql-migration.md) and [Playwright testing documentation](docs/playwright-e2e-testing.md) as appropriate.

Review relevant check results before merging. A successful CI run is not the same as confirmation that every separate workflow or external quality check has passed. In particular, Playwright runs independently of Go CI and is not a direct dependency of image publication or deployment.

See the [CI/CD documentation](docs/ci-cd.md) and [software quality documentation](docs/software-quality.md) for workflow details.

## Deployment and project completion

The configured deployment workflow starts after a successful Go CI run triggered by a push to `main`. During the operational phase, this deployed the application to the Azure VM. The VM has since been shut down at the end of the project.

The deployment workflow remains present in the repository snapshot. Its existence does not mean that deployment is currently possible, or that it has been disabled in GitHub. Coordinate any further merges with the group and check the deployment workflow's enabled status before merging documentation changes or other updates while the VM is offline. If the workflow is enabled, a successful Go CI run after a push to `main` can trigger a deployment attempt.

No changes to the deployment workflow or infrastructure are prescribed as completed work by this document.
