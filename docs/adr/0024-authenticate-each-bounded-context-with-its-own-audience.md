# 0024 — Authenticate each bounded context with its own audience

Status: Accepted

## Context

Backoffice and audit were reached by the browser with the user-manager session cookie, and the backoffice and audit services authorized with a `UserAuthor` (role and subscription memberships). Two things were wrong. Access tokens did not name the context they were for: protocol set `aud` to the protected resource id and user manager used its own issuer as audience, so a token was not bound to a URL a context could check. And backoffice and security carried an `Author` in about 25 use cases, although their only decision is "does this resource belong to the caller's subscription". Identity and role are user-manager concerns.

## Decision

1. **Authentication per context.** User manager authenticates with the session cookie. Backoffice and audit authenticate with a `Bearer` access token. Protocol keeps `/v1/oauth2/authorize` public and authenticates clients at `/token`. Why: only user manager has browser sessions; every other context is called by clients.
2. **Audience is the context's URL.** Each context validates `aud` equal to its own configured URL (`USER_MANAGER_URL`, `BACKOFFICE_URL`, `AUDIT_URL`). Protocol issues `aud` = the `url` of the protected resource ([PostgresAudienceResolver](../../internal/bounded_contexts/protocol/session/infrastructure/postgres_audience_resolver.go)); the seed sets each resource URL from the same environment variable. User manager signs its session tokens with its own URL as `aud`. Why: a token cannot be replayed against another context, and ADR-022 gives every context its own base URL.
3. **Who each context accepts** ([machine.go](../../internal/server/shared/middlewares/authentication/authenticators/machine.go), [client_policies.go](../../internal/server/shared/middlewares/authentication/authenticators/client_policies.go)). Audit accepts only the Gas User Manager client (`GAS_BACKOFFICE_CLIENT_ID`). Backoffice accepts any client of the GAS subscription (`GAS_SUBSCRIPTION_ID`, read live from `backoffice.clients`). The seed gives that client `client_credentials` and the scopes of both resources.
4. **Ownership replaces the Author in backoffice and security.** The Bearer middleware puts the client's subscription in the context (`vo.WithSubscriptionOwner`); commands and queries carry `owner ids.SubscriptionId`; services call `resource.EnsureSubscriptionAccess([]SubscriptionId{owner})`. `SubscriptionAuthorizer` moved to user manager, the only context that still has users and memberships. Backoffice aggregates no longer store `author_id`/`author_role` and their events carry no author.

## Alternatives considered

- **Keep cookie access to backoffice and audit.** No frontend change, but keeps the `Author` everywhere and leaves tokens without a bound audience. Rejected.
- **Audience as the protected resource id (status quo).** Works inside one process but is not a URL each context can compare with its own configuration. Rejected for ADR-022.
- **Put the GAS subscription in a token claim** instead of reading the client. Saves one query per request but keeps authorization state in tokens that live up to an hour. Not chosen; the read is a single indexed lookup.

## Consequences

Breaking, with no data migration (the database is recreated before production; the author columns were dropped from the initial migrations):
- The browser can no longer call `/v1/backoffice` or `/v1/audit` directly. User manager must call them as a client (not implemented yet).
- Tokens need `url` on their protected resource; resources without a URL cannot be issued tokens.
- Locally all contexts share one process and port, so the three URLs are the same string unless configured otherwise; the signing issuer (`iss`, the protected resource id) and `typ` still tell the contexts apart.
- The seed client combines `authorization_code` and `client_credentials`, so it no longer binds a managed resource. This makes the managed-client parts of [ADR-019](0019-require-a-management-client-for-new-protected-resources.md) and [ADR-020](0020-authorize-backoffice-api-operations-with-scoped-access-tokens.md) obsolete for backoffice access.
- Totals by author are no longer produced for backoffice events, since they carry no author.

## Verification

With `unset GOROOT`: `go build ./...`, `go vet ./...`, `go vet -tags integration ./...`, `go test -count=1 ./...` and `golangci-lint run ./...` pass (0 issues). Unit tests cover audience and issuer claims, the GAS-subscription and single-client policies, ownership denial per use case and the seed. Not run: PostgreSQL integration tests, a live login, a real token exchange with the audience resolver and the seed against a database.

## Still open

- User manager does not yet call backoffice or audit on behalf of the frontend.
- `vo.ClientActor`, `ScopeMiddleware` and the scope-provisioning code remain from ADR-020; decide whether to remove them.
- Handlers of the user manager keep the `Author`; reviewing it is out of scope here.
