# 0013 — Store backoffice sessions in PostgreSQL

Status: Accepted

## Context

The application already runs PostgreSQL. A separate hosted Valkey instance
would cost about €15 per month at the project's current usage.

## Decision

Inject the PostgreSQL implementation of the session repository at API startup
and reuse the application's existing connection pool. PostgreSQL stores the
current access and refresh token IDs, the access token expiry and encrypted
CSRF token. The original login time determines the eight-hour deadline, and a
version-checked update rotates both token IDs in one statement.

Keep the Valkey adapter and its integration test available. The API's runtime
configuration uses `POSTGRES_DSN`.

## Consequences

The deployment applies the session version and access-token migrations before
starting the API. Sessions without the current token records require a fresh
login. For a clean cutover, stop the backoffice API instances and run the
[session cleanup script](../../scripts/clear-backoffice-sessions.sql) against
the target PostgreSQL database before starting the new release. Existing Valkey
sessions also require a fresh login after the cutover.

## Verification

The migrations and both PostgreSQL session repository integration tests passed
on a disposable PostgreSQL 17 database. The tests covered concurrent refresh,
revocation, expiry, CSRF encryption and legacy sessions. The cleanup script
removed all rows from the test session table.

`go test ./...` and `golangci-lint run --build-tags=integration ./...` passed.
