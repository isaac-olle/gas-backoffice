# 0020 — Authorize backoffice API operations with scoped access tokens

Status: Superseded by ADR-026

## Context

Federated login establishes a user session. GAS already issues its own backoffice access token with a signed `scope` claim, and the backoffice authenticates it against the session. Data routes use roles and subscription access. The route provider does not install the existing scope middleware. Separately, the protocol's client credentials flow already requires explicit scopes, checks them against the client and issues an access token for the selected resource. Today the backoffice authentication middleware resolves a user even for bearer requests. A machine therefore needs an API authorization policy and a machine authentication path. [Session token issuer](../../internal/bounded_contexts/user_manager/auth/infrastructure/bus_token_generator.go), [client credentials grant](../../internal/bounded_contexts/protocol/session/application/token/flows/client_credentials_grant.go) and [routes](../../internal/server/route_providers/backoffice.go).

## Decision

1. Treat Gas Backoffice as the audience for management API access. Define each exposed operation's required GAS scope and allowed actor types. Machine access is opt-in per operation. An authenticated client with no matching scope receives no authority for that operation. OIDC identity scopes carry no management permissions.
2. Reuse the client credentials flow. A machine requests explicitly granted GAS scopes and presents the resulting access token as a bearer token. Validate the signature, issuer, expiry, GAS audience and an explicit signed indication of token purpose and machine grant. Define that indication at issuance before enabling machine traffic. Header transport or a client ID alone cannot distinguish machine and user tokens. Reject ID tokens, refresh tokens and tokens for other resources. [JWT access token validation](https://www.rfc-editor.org/rfc/rfc9068.html#section-4).
3. Pass the authenticated actor explicitly to the use case. For a machine, require the operation scope and a current eligible client binding to the target PR as defined in ADR-019. For a user on a migrated operation, require the operation scope as well as the existing role and subscription checks. Apply the same target restrictions to reads and lists. Return 401 for invalid credentials and 403 for a valid token missing the required permission.
4. Migrate the first-party frontend per operation. Keep its current session, CSRF, refresh rotation and authorization checks during transition. Before enforcing a new scope for users, determine whether the frontend actually uses the operation, explicitly approve the corresponding client grant, and issue an updated GAS access token through login or refresh. Bound issuance by the approved GAS grants and the permissions requested for that session. Never derive management permissions from external identity-provider scopes. Refresh must preserve the session's authorization ceiling and honor removed grants. Legacy unscoped sessions must obtain a suitable token to use a migrated operation.

## Credentials accepted by each route

The Gas Backoffice API is the protected resource. Its first management client is Gas User Manager. The browser uses user manager's authorization-code login and session cookie, with CSRF on writes and the signed-in user as actor. Machine access requires a client-credentials access token from the protocol token endpoint, presented directly as a bearer token.

## Middleware implementation

Each protected route declares exactly one credential policy. OnlyUsers accepts the session token issued by user manager via cookie. OnlyClients accepts a client-credentials access token issued by protocol via bearer. Backoffice delegates user authentication to user manager, and audit uses the same session authentication with an administrator role requirement.

The route middleware extracts the credential and supplies the verification strategy to the shared token authenticator. The authenticator hands the token to that strategy and applies the resulting authenticated request context. Session and machine verification receive a Go context and token. The session path also receives the CSRF proof and whether it is required.

OnlyUsers resolves a GAS session from its cookie and checks the allowed browser origin. Cookie-authenticated writes require CSRF validation. OnlyClients verifies a bearer against the protocol machine access-token profile. Callback, CSRF, refresh and logout use dedicated origin gates.

Authorization follows authentication. A user-only route may pass a RoleMiddleware configured with its allowed roles to `OnlyUsers`. Role and scope middleware can apply additional checks to the resulting actor on individual operations. Logout uses a dedicated session resolver in the same authentication package so an expired access token can be recovered using the refresh cookie during logout.

### Implementation inventory

| File | Types and responsibilities |
| --- | --- |
| internal/server/middlewares/authentication/authenticators/user_manager.go | UserManager verifies the session and its CSRF proof where required. |
| internal/server/middlewares/authentication/authenticators/backoffice.go | Backoffice verifies the protocol token using the configured Gas Backoffice audience. |
| internal/server/middlewares/authentication/only_users.go | UserManager exposes OnlyUsers, which extracts the cookie and checks browser origin. |
| internal/server/middlewares/authentication/only_clients.go | Backoffice exposes OnlyClients, which extracts the bearer, and delegates OnlyUsers to UserManager. |
| internal/server/middlewares/authentication/jwt_authenticator.go | The injected JWTAuthenticator receives the token and verification strategy on each call and installs the authenticated context. |
| internal/server/middlewares/scope_middleware.go | ScopeMiddleware is available to enforce the scope declared by a route. |
| internal/shared/domain/vo/client_actor.go | Typed request context for the client ID. |
| internal/bounded_contexts/protocol/session/token_claims.go | MachineAccessTokenType identifies access tokens issued through client credentials. |
| internal/bounded_contexts/protocol/session/infrastructure/bus_access_token_generator.go | BusAccessTokenGenerator signs the machine token type. |
| internal/bounded_contexts/backoffice/scopes/application/get/{query,service}.go | Query carries the machine actor and its token scopes. Service checks the live grant and the actual parent of the scope. |
| internal/server/handlers/scopes/get_scope.go | GetScopeHandler passes the resolved actor to the query. |
| internal/server/route_providers/backoffice.go | Backoffice registers GET /v1/backoffice/scopes/:scope_id for users. Machine route selection is pending. |
| internal/server/route_providers/user_manager.go | UserManager uses its own cookie middleware for subscription, membership and user routes. |
| internal/server/route_providers/audit.go | Audit owns the system-administrator policy for event and error logs and uses UserManager to authenticate the session. |
| cmd/api/bootstrap/bootstrap.go and cmd/api/bootstrap/modules/backoffice.go | Bootstrap supplies the configured GAS audience and live grant check. |

The browser cookie path checks the configured origin and validates the session. A valid machine bearer uses the signed token and the route policy, independent of Origin. The protocol token discriminator is required on the machine path, so clients obtain a newly issued access token after rollout. User integrations sending a backoffice session token as a bearer must use the session cookie after cutover.

## Alternatives considered

Giving a machine a synthetic user role would reuse today's middleware but would give subscription membership the wrong meaning. Applying scope middleware to all current sessions immediately would interrupt frontend actions before their tokens carry the required grants. Enforcing the policy operation by operation allows each route to ship with its issuance path and access tests.

## Consequences

The eight permissions in ADR-019 cover its resource-management use cases. Other backoffice operations need their own policy before they can accept limited clients. The seed grants the eight permissions to the Gas User Manager OAuth client alongside its OIDC scopes. Moving a frontend action to scoped authorization still requires session token issuance and API enforcement for that operation.

## Plan

1. Inventory route, actor, required scope and target check, starting with client and scope management. Keep login, refresh and bootstrap under their dedicated authentication policies.
2. Implement and verify the machine token profile and actor resolution first. Exercise issuance and API calls end to end with a read-only manager. Verify that writes, another PR in the same subscription, an identity-only token and a token for another audience are rejected.
3. For each human-facing operation, verify cookie login and refresh, reduced grants, insufficient role and cross-subscription access before enforcing the required scope. Retire the legacy policy for that operation at cutover.

## Still open

Define the frontend scope request contract and the policy for additional machine routes. ADR-019 owns the catalog, provisioning and client-to-resource binding.

## Follow-up: superseded in part (ADR-024)

Backoffice and audit authenticate by Bearer token bound to their own URL as audience; see [ADR-024](0024-authenticate-each-bounded-context-with-its-own-audience.md).
