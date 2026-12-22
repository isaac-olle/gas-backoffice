# 0023 — Organize the HTTP server by bounded context

Status: Accepted

## Context

`internal/server` grouped code by technical kind: `route_providers/` (one file per context), `handlers/<aggregate>/` and `middlewares/` (all middlewares together). Ownership was hard to see: a user-manager path-param middleware sat next to a backoffice one, and the route files were the only hint of which context a handler served. The public paths made it worse: user manager, backoffice and audit all answered under `/v1/backoffice` (ADR-021 kept that "for client compatibility"), while protocol used `/oidc/...`. A route's URL did not say which bounded context owned it, which also blocks the direction of ADR-022 (each context behind its own HTTP contract and base URL).

Constraints: one binary and one database stay; Go ignores directories whose name starts with `_` in `./...`, so a folder named `_shared` would silently drop its tests from `go test ./...`.

## Decision

1. **One directory per bounded context under `internal/server/`**: `user_manager/`, `backoffice/`, `audit/`, `protocol/`, each with `handlers/`, `middleware/` (only when the context has its own) and `route_provider.go`. Why: ownership is visible from the path, and a context can be lifted out with its handlers and middleware together.
2. **`server.go` and `route_registrar.go` stay at the root**; the registrar only wires providers. Operational `seed/` is not a context and has its own folder.
3. **Middleware used by more than one context lives in `internal/server/shared/`** (`middlewares/`, `helpers/`, `handlerstest/`, authentication). Context-specific middleware (path params, subscription resolver, logout, seed token) stays in its context. Why: sharing is explicit and one-way. The folder is `shared`, not `_shared`, because of the Go `_` rule above.
4. **Every endpoint is under `/v1/<bounded_context>/...`**: `/v1/user_manager`, `/v1/backoffice`, `/v1/audit`, `/v1/oauth2` (authorize, token, jwks, `callback/:idp_id`). The seed keeps `POST /v1/seed`. Why: the URL names the owner, so per-context routing, gateways or base URLs (ADR-022) need no path rewriting.
5. A route test ([route_registrar_unit_test.go](../../internal/server/route_registrar_unit_test.go)) asserts the expected routes per context and that every route starts with an allowed prefix.

## Alternatives considered

- **Keep layout, only change paths.** Cheapest, but ownership stays hidden in file names; rejected because the layout problem was the motivation.
- **Keep everything under `/v1/backoffice`** (ADR-021). Zero client breakage, but a URL that lies about ownership; rejected by the team.
- **`/oidc/...` for protocol.** Was the AGENTS.md rule ("protocol endpoints keep the protocol's own paths"). Deliberate exception: the issuer path is configurable and OAuth2 clients read endpoints from configuration/metadata, so `/v1/oauth2` costs only a redirect-URI update, and it keeps the "prefix names the context" invariant.
- **`_shared` folder.** Matches an older naming idea but hides its tests from `./...`; rejected.

## Consequences

Better: ownership and review boundaries are visible; each context's routes are self-contained.

Breaking, needs coordinated rollout:
- OIDC endpoints moved to `/v1/oauth2/{authorize,token,jwks}`; the IdP callback is `/v1/oauth2/callback/:idp_id`, so the redirect URI registered at each identity provider (e.g. Google console) must change.
- The token endpoint and `private_key_jwt` audience default is now `<PROTOCOL_URL>/v1/oauth2/token`; clients signing assertions for the old audience will be rejected.
- Refresh cookie path is `/v1/user_manager/auth`; sessions issued before the change keep a cookie with the old path until re-login.
- Frontend and scripts must call `/v1/user_manager/...` (auth, users, subscriptions) and `/v1/audit/...` (errors, events, totals).

This ADR supersedes the "keep the public `/v1/backoffice` routes" point of ADR-021 and the `/oidc/...` line of AGENTS.md.

## Verification

With `unset GOROOT`: `go build ./...`, `go vet ./...`, `go vet -tags integration ./...` and `go test -count=1 ./...` pass; `golangci-lint run` on server, cmd, config, audit, user_manager and shared reports 0 issues. The route test covers prefixes. Not run: PostgreSQL integration tests, and nothing was exercised against a live API, a real login or the seed endpoint.

## Still open

- `deploy/gas.postman_collection.json`: only real routes remapped; other entries were already stale.
- `krakend.json` and `deploy/terraform` untouched.
- ADR-014/0005/0020/0021 still quote old paths (historical).
