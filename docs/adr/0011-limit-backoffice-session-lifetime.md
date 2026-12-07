# 0011 — Limit backoffice sessions to eight hours

Status: Accepted

## Context

Backoffice access JWTs lasted 24 hours, while their cookies lasted one hour. Each
successful refresh started another 30-day refresh window. PostgreSQL already records
the original session creation time.

## Decision

1. Expire the session eight hours after login. Use `created_at` to enforce the deadline
   during authentication, CSRF recovery and refresh verification. Check it again in
   the atomic refresh rotation.
2. Limit each access JWT and its cookie to one hour. Cap them at the original session
   deadline, which also applies to the refresh JWT and its cookie.

## Alternatives considered

An eight-hour refresh window that starts over at each rotation would still allow
continuous renewal. A separate expiration column would duplicate a deadline that
can be derived from the existing creation timestamp.

## Consequences

Sessions older than eight hours require a new login at rollout. Recent sessions keep
their original login time and receive the new token and cookie durations on refresh.

## Verification

`golangci-lint run --build-tags=integration ./...` and `go test ./...` passed,
including unit tests for refresh close to the deadline and cookie lifetimes.
The JWT adapter integration test passed with a signed token capped at the supplied
deadline. The PostgreSQL session integration test compiled. Running it requires a
migrated test database.

## Still open

An inactivity timeout is a separate policy.
