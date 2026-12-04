# 0009 — Validate and consume client assertions before issuing tokens

Status: Accepted

## Context

GAS used the registered client key to verify the signature on a `private_key_jwt` assertion.
That check established who signed the JWT. A client assertion also needs an intended recipient,
an expiration and an identifier that prevents reuse.

## Decision

1. Verify the signature and the registered algorithm. Require `iss` to equal the client ID in
   `sub`, an unexpired `exp`, a non-empty `jti`, and the configured audience in `aud`.
   The client assertion and key pair verifiers use the shared JWT claim verifier for issuer,
   audience and time checks.
2. Use the URL of the public token endpoint as the audience. Set
   `GAS_CLIENT_ASSERTION_AUDIENCE` when that URL differs from `GAS_PROTOCOL_URL` plus
   `/oidc/token`. The client must use the exact configured value.
3. Keep cryptographic verification and claim extraction in Security. The protocol assertion
   adapter requires an expiration within the next five minutes and remembers the client ID and
   hashed JWT ID in memory for five minutes. A lock makes the check and insertion atomic
   within the process.

## Alternatives considered

Expiration alone would allow reuse during the validity window. A shared table could enforce use
across instances and restarts, at the cost of a database write during client authentication.

## Consequences

Clients must generate a fresh assertion with a new `jti` for every token request, including retries
after a grant error. Each process has its own cache and starts with an empty cache on restart.
See [OpenID Connect Core §9](https://openid.net/specs/openid-connect-core-1_0.html#ClientAuthentication).

## Verification

`golangci-lint run ./...` and `go test ./...` passed. The protocol adapter integration test
passed for the five-minute expiration limit and concurrent reuse within one process. The JWT
integration tests passed for signed client assertions backed by PostgreSQL and for key pairs.
