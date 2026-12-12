# 0012 — Store backoffice sessions and active tokens in Valkey

Status: Superseded by [ADR-013](0013-store-backoffice-sessions-in-postgresql.md)

## Context

Every authenticated backoffice request needs a revocation check. Previously the
session record stored only the current refresh token ID. Access tokens were
validated by signature and expiry, then checked against the session ID.

## Decision

Valkey is the required runtime store for backoffice session state. Each session
record contains its `sid`, one access-token record and one refresh-token record
(each with its `jti` and expiry), encrypted CSRF token, authorization data and
original eight-hour deadline from [ADR-011](0011-limit-backoffice-session-lifetime.md).

Each access and refresh JWT carries a unique `jti`; its existing `typ` claim
identifies it as `backoffice_access` or `backoffice_refresh`. On refresh, both
token IDs are replaced atomically. This invalidates the previous access token
immediately and rotates the refresh token. Logout tombstones the session record
atomically, making both tokens under its `sid` unusable.

The session aggregate owns token registration, refresh rotation and CSRF
behavior. Application services load, mutate and save it through the shared
repository contract. Valkey persists the aggregate using version-checked atomic
updates and an expiry at the original session deadline. PostgreSQL retains the
same aggregate contract for integration coverage but is not selected at runtime.

The API fails at startup if `VALKEY_URL` is empty or Valkey is unavailable. The
Terraform input is required. PostgreSQL continues to hold users, authorization
data, audit events and the event outbox.

## Alternatives considered

Keeping only the current refresh token ID would not allow Valkey to check
whether the current access token remains active. Keeping older access token IDs
until they expire would allow several access tokens per session. The chosen
model keeps one current access token and one current refresh token. Copying
sessions between stores would require coordinating refresh and logout across
both stores.

## Consequences

Use a shared Valkey endpoint and a `rediss://` URL for the hosted service. All
API instances must use the same backend. Sessions from PostgreSQL do not carry
over; users with an open session must log in again at cutover. The PostgreSQL
session table and adapter remain available for integration coverage, but are
not a runtime fallback.

## Verification

`go test ./...` and `golangci-lint run --build-tags=integration ./...` passed.
Database-backed integration tests were not run in this environment because the
Docker CLI is unavailable; the Valkey and PostgreSQL integration suite should run
in CI before deployment.

## Still open

The deployment needs a Valkey endpoint and the required `VALKEY_URL` runtime
secret before rollout.
