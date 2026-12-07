# 0010 — Bind federated login to the browser

Status: Accepted

## Context

The backoffice accepted any valid, unexpired `state` at `/auth/callback`. The encrypted state
carried the PKCE verifier and identity provider reference. It needed to also identify the browser
that initiated the login.

## Decision

1. Generate a fresh random value on `/auth/login`. Send it only in a host-only `Secure`,
   `HttpOnly` cookie and include its SHA-256 digest in the encrypted `state`. Both expire after
   ten minutes. The `__Host-` prefix limits which host can set the cookie.
2. The session creation service compares the cookie's digest with the decoded state's digest
   before exchanging the authorization code. A missing or mismatched cookie fails the callback.
3. Use `SameSite=None` so the cookie can accompany the frontend's credentialed cross-origin
   callback. The callback keeps its allowed-origin check and clears the cookie on success.

## Alternatives considered

Persisting login attempts server-side would require a shared store and attempt cleanup. The
encrypted state can carry the digest and expiry for this check.

## Consequences

Each API host supports one pending login per browser. Starting another login replaces the cookie.
Attempts started before deployment must restart at `/auth/login`.

## Verification

`golangci-lint run ./...` and `go test ./...` passed. Unit tests cover cookie creation and clearing,
and rejection before token exchange when the cookie is missing or mismatched. Two local OIDC
integration tests passed, including a round trip through the state encoder with the binding digest.
Browser behavior in dev remains to be verified.
