# 0007 — Distinguish backoffice access and refresh tokens

Status: Accepted

## Context

The backoffice issues access and refresh JWTs with the same signing resource, issuer and audience. Refresh tokens have a longer lifetime and carry `typ: backoffice_refresh`. The API middleware verified issuer, audience and expiry but allowed a JWT without checking its purpose.

## Decision

1. Sign every backoffice access token with the payload claim `typ: backoffice_access`. Protected routes require that value alongside signature, issuer, audience and expiry checks.
2. Keep `typ: backoffice_refresh` for refresh tokens. The refresh verifier requires that value. CSRF recovery and logout validate the type expected for each cookie. They can look up the session from a refresh cookie through an explicit refresh path.

This makes the validation rules for the two JWT types mutually exclusive, as described in [RFC 8725 §3.12](https://www.rfc-editor.org/rfc/rfc8725.html#section-3.12).

## Alternatives considered

Issuer and audience alone match both tokens. A distinct audience or signing key would also separate the tokens, with additional changes to the existing refresh token contract.

## Consequences

Access tokens issued before the type claim was added are rejected. An active browser session can obtain a typed access token with its existing refresh cookie. A session without a valid refresh token needs a new login. The refresh token payload keeps the existing type value.

## Verification

`golangci-lint run ./...` and `go test ./...` passed. Unit tests cover the distinct emitted types and the access type required by the authentication middleware. The transition with an existing browser session remains to be verified in dev.
