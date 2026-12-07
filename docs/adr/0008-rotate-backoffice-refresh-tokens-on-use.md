# 0008 — Rotate backoffice refresh tokens on use

Status: Accepted

## Context

Each successful refresh issued a new JWT. Earlier refresh JWTs for that session remained valid
until their own expiration or logout. A successful refresh must consume the token it used.

## Decision

1. Assign each refresh JWT a random UUID in its signed `jti` claim. Store the current ID on the
   session row at login. Refresh, CSRF recovery and logout verify that a refresh cookie carries
   the current ID for an active session.
2. Verify CSRF, read current permissions and sign both replacement tokens before rotating the ID.
   A conditional PostgreSQL update replaces the ID only while the session is active and the
   supplied ID still matches. Send the replacement cookies only after that update succeeds.
3. Reject an already consumed token without revoking the session. Two overlapping refreshes
   can use the same cookie, and revocation would terminate the successful request's session.

## Alternatives considered

Shortening the token lifetime would reduce how long a consumed token could be reused. Checking
the current ID and then writing the replacement in separate, unconditional operations would
allow both concurrent requests to succeed.

## Consequences

Apply the migration before deploying the application. Sessions created before the migration have
no current refresh token ID. Their access cookies remain usable until expiry or logout, then login
creates a new session. If the browser loses the successful refresh response before receiving the
replacement cookie, it needs to log in again.

## Verification

`golangci-lint run ./...` and `go test ./...` passed. The PostgreSQL 17 integration test
passed after applying all migrations. It submitted two concurrent updates with the same current ID
and verified that exactly one succeeded and that logout prevented further rotation.

## Still open

The original refresh JWT lifetime was 30 days from issuance. [ADR-011](0011-limit-backoffice-session-lifetime.md)
sets an absolute session lifetime. An inactivity limit still requires a separate policy.
