# Authentication and Session Management

## Overview

Maxi Knows uses username and password authentication with database-backed sessions. User accounts and sessions are stored in PostgreSQL. Authentication is implemented in Go using `net/http`, the standard library's cryptographic packages and `golang.org/x/crypto/bcrypt`.

## Authentication endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/api/register` | Register a new user |
| POST | `/api/login` | Verify credentials and create a session |
| POST | `/api/logout` | Delete the current session |
| POST | `/api/change-password` | Complete a required password change |

## Password hashing

Passwords for new users are hashed with bcrypt before being stored in the database. Bcrypt uses a configurable computational cost and a salt, making password guessing more expensive than with MD5. The application uses `bcrypt.DefaultCost`.

### Migration from MD5 to bcrypt

SonarCloud identified the use of MD5 for password hashing as a security issue. Existing accounts already had MD5 hashes in the database, so removing MD5 verification immediately would have prevented those users from logging in.

The application therefore supports a gradual migration:

1. If the stored hash is a bcrypt hash, the password is verified using bcrypt.
2. Otherwise, the application checks the password against the old MD5 hash using a constant-time comparison.
3. If the MD5 verification succeeds, the password is hashed with bcrypt and the stored hash is replaced before the session is created.

MD5 is retained only for verifying old passwords. It is not used to store new passwords.

## Session management

After a successful login, the application generates a random 32-byte session token using `crypto/rand` and encodes it as hexadecimal. The original token is sent to the browser in a cookie named `session`. Only its SHA-256 hash is stored in PostgreSQL.

The `sessions` table contains:

| Column | Type | Purpose |
|---|---|---|
| `token_hash` | TEXT (primary key) | SHA-256 hash of the session token |
| `user_id` | BIGINT (foreign key) | References `users.id` |
| `expires_at` | BIGINT | Expiration time as a Unix timestamp |

When a request contains a session cookie, the application hashes the token and looks up the corresponding non-expired session in the database to identify the user.

Sessions expire 24 hours after login. Storing sessions in PostgreSQL means they are not tied to the lifetime of an application container.

### Cookie settings

| Setting | Value | Purpose |
|---|---|---|
| `HttpOnly` | `true` | Prevents JavaScript from reading the session cookie |
| `Secure` | `true` | Restricts cookie transmission to secure connections |
| `SameSite` | `Lax` | Restricts cookie transmission in cross-site requests |
| `Path` | `/` | Makes the cookie available throughout the application |
| `MaxAge` | 86400 seconds | Sets the cookie lifetime to 24 hours |

The cookie also has an `Expires` value corresponding to the session expiration time. Production traffic uses HTTPS through Nginx.

### Logout and expiration

Logout uses a POST request. The application deletes the session matching the cookie's token hash and instructs the browser to remove the cookie. A deleted session or an expired session can no longer be used to authenticate requests.

## Required password changes

The `users` table contains a boolean column named `must_change_password`. When it is true, the user is redirected to `/change-password` after login.

The `PasswordResetGate` middleware checks the flag for authenticated users. It redirects normal page requests to the password change page and rejects other API requests with HTTP 403. Routes required for login, registration, logout, password changes and static resources remain accessible.

The new password must not be empty or consist only of whitespace, must be no more than 72 bytes, must match the confirmation and must differ from the current password. After validation, the new bcrypt hash is stored and `must_change_password` is set to false in the same SQL update.

## Cross-origin protection

The server wraps its routes with Go's `http.NewCrossOriginProtection().Handler(...)` to reject unsafe cross-origin requests. This provides additional protection against Cross-Site Request Forgery (CSRF), alongside the `SameSite=Lax` session cookie.

## Testing

- The [Playwright authentication test](../go/tests/e2e/tests/auth.spec.js) covers registration, login and logout through the browser.
- The [smoke test](../scripts/smoke.sh) can run the authentication flow with `FULL=1`, including verification that a deleted session cannot be reused.
- Automated tests that create users use separate test databases rather than production data. `FULL=1` creates accounts and must not be used against production.
- See [Playwright E2E testing](playwright-e2e-testing.md) and [CI/CD](ci-cd.md) for the test environment and workflow details.

## Historical authentication development (SQLite)

### Initial endpoint verification

Before session management was implemented, manual Postman tests showed that registration and credential verification worked at the HTTP response level, but successful login did not establish a session. The development log records the following results for that earlier Go implementation:

| Scenario | Historical result |
|---|---|
| Registration with valid data | HTTP 303 |
| Registration with missing fields | HTTP 422 |
| Registration with an existing username | HTTP 409 |
| Login with correct credentials | HTTP 303 |
| Login with an incorrect password | HTTP 401 |
| Login with an unknown username | HTTP 401 |
| Login without a password field | HTTP 422 |
| Session creation after login | No `Set-Cookie` header |
| Logout | HTTP 200 with a JSON response |
| Actual session invalidation | Not demonstrated |

Bcrypt password hashing was already reported to work. However, the successful login response alone did not establish that the user remained authenticated. The old logout endpoint returned a message rather than invalidating a session.

### Session implementation and manual verification

The original Python application used Flask sessions. Its behaviour served as a reference when database-backed sessions were introduced in Go. At that stage, the `sessions` table was stored in SQLite. The page handlers were updated to identify the logged-in user from the session cookie and display the username in the navigation.

Logout changed from GET to POST. Replacing the navigation link with a form and button initially disrupted the navigation layout; the CSS was adjusted to restore it. Cross-origin protection was also introduced.

Manual checks in Postman, DataGrip and the browser were recorded in the development log:

- Login created a session, and the user remained logged in after a page reload.
- After logout, the observed number of active sessions in SQLite decreased from three to two.
- An initial cross-origin protection test returned HTTP 303 because the server had not been restarted. After restarting it, a request with a foreign origin was rejected with HTTP 403, as expected.
- Missing imports, a function placed in the wrong session file and a missing closing brace were corrected during development. `go test ./...` subsequently completed without build errors. At that stage, automated Go tests had not yet been implemented, so this was not evidence of automated authentication test coverage.

### Missing sessions table and follow-up

A later refactoring revealed that login could return HTTP 500 (`Could not save session`) on databases where the `sessions` table had not been created manually. The SQLite implementation was updated to create the table at startup with `CREATE TABLE IF NOT EXISTS`.

The development log also identified follow-up work: automated testing, verification that a deleted session token could not be reused, updating the Swagger documentation, and checking HTTPS and secure cookies in deployment. The subsequent smoke test added a check for reuse of an old session after logout; browser-based authentication tests were also added. The original Swagger files are no longer part of the repository; see [Choices and challenges](choices-and-challenges.md) for the history of the API documentation.

The SQLite startup fix is historical. In the final PostgreSQL implementation, the table is defined in [the SQL schema](../go/migrations/001_initial_schema.sql), and the application verifies the database connection at startup rather than creating the session table itself. See [PostgreSQL migration](postgresql-migration.md) and [HTTPS and domain](https-and-domain.md) for the later changes.

These observations describe earlier development and testing, not new test results for the final PostgreSQL revision.

## Limitations

- Accounts that have not logged in since the transition to bcrypt may still have MD5 hashes. A future migration or account recovery strategy could remove the remaining MD5 support.
- The password change handler updates the password and reset flag, but does not revoke all existing sessions belonging to the account.

## Related source files

- [Password hashing](../go/internal/auth/password.go)
- [Session tokens](../go/internal/auth/session.go)
- [Authentication handlers](../go/internal/handlers/auth.go)
- [Password change handler](../go/internal/handlers/change_password.go)
- [Password reset middleware](../go/internal/handlers/password_gate.go)
- [Session storage](../go/internal/storage/sessions.go)
- [Password change storage](../go/internal/storage/change_password.go)
- [Routes](../go/internal/handlers/routes.go)
- [HTTP server configuration](../go/cmd/maxi-knows/main.go)
- [Database schema](../go/migrations/001_initial_schema.sql)
