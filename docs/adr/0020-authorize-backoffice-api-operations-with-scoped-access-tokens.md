# 0020 — Authorize backoffice API operations with scoped access tokens

Status: Proposed

## Context

Federated login establishes a user session. GAS already issues its own backoffice access token with a signed `scope` claim, and the backoffice authenticates it against the session. Data routes use roles and subscription access. The route provider does not install the existing scope middleware. Separately, the protocol's client credentials flow already requires explicit scopes, checks them against the client and issues an access token for the selected resource. Today the backoffice authentication middleware resolves a user even for bearer requests. A machine therefore needs an API authorization policy and a machine authentication path. [Session token issuer](../../internal/bounded_contexts/backoffice/auth/infrastructure/bus_token_generator.go), [client credentials grant](../../internal/bounded_contexts/protocol/session/application/token/flows/client_credentials_grant.go) and [routes](../../internal/server/route_providers/backoffice.go).

## Decision

1. Treat Gas Backoffice as the audience for management API access. Define each exposed operation's required GAS scope and allowed actor types. Machine access is opt-in per operation. An authenticated client with no matching scope receives no authority for that operation. OIDC identity scopes carry no management permissions.
2. Reuse the client credentials flow. A machine requests explicitly granted GAS scopes and presents the resulting access token as a bearer token. Validate the signature, issuer, expiry, GAS audience and an explicit signed indication of token purpose and machine grant. Define that indication at issuance before enabling machine traffic. Header transport or a client ID alone cannot distinguish machine and user tokens. Reject ID tokens, refresh tokens and tokens for other resources. [JWT access token validation](https://www.rfc-editor.org/rfc/rfc9068.html#section-4).
3. Pass the authenticated actor explicitly to the use case. For a machine, require the operation scope and a current eligible client binding to the target PR as defined in ADR-019. For a user on a migrated operation, require the operation scope as well as the existing role and subscription checks. Apply the same target restrictions to reads and lists. Return 401 for invalid credentials and 403 for a valid token missing the required permission.
4. Migrate the first-party frontend per operation. Keep its current session, CSRF, refresh rotation and authorization checks during transition. Before enforcing a new scope for users, determine whether the frontend actually uses the operation, explicitly approve the corresponding client grant, and issue an updated GAS access token through login or refresh. Bound issuance by the approved GAS grants and the permissions requested for that session. Never derive management permissions from external identity-provider scopes. Refresh must preserve the session's authorization ceiling and honor removed grants. Legacy unscoped sessions must obtain a suitable token to use a migrated operation.

## Credentials accepted by each route

The Gas Backoffice API is the protected resource. Its first management client is Gas Backoffice Frontend. The frontend uses the existing authorization-code login and backoffice session cookie, with CSRF on writes and the signed-in user as actor. Its association to the resource grants no machine authority. A machine obtains its access token from the protocol token endpoint and presents that exact bearer token directly to a management operation. There is no token exchange, backoffice login or user session on this path.

## Middleware implementation

Compose authentication and authorization as an ordered Gin middleware chain. Cookie authentication handles a present session cookie and delegates when it has no cookie credential. A present but invalid cookie fails authentication. Bearer authentication validates the protocol access token and adds its typed actor and scopes to request context. Route-level scope middleware runs after authentication and before the handler. Cookie-authenticated routes continue to apply user role, subscription and CSRF policies. Bearer-enabled routes apply their declared operation scope and target-resource authorization. A route may explicitly accept both actor types with their respective checks.

The shared scope context helpers and `ScopeMiddleware` already exist. The current backoffice `Authentication` middleware resolves explicit bearer tokens through the user-session verifier, so it cannot yet admit protocol-issued machine tokens. Separate the cookie and bearer authentication middleware and compose them only on routes that support both. Keep login, refresh, logout and bootstrap on their dedicated policies.

### Implementation inventory

| File | Types and responsibilities |
| --- | --- |
| internal/server/middlewares/management_authentication.go | CookieAuthentication, ManagementBearerAuthentication and ManagementScopeMiddleware compose the two credential paths and the operation permission. |
| internal/shared/domain/vo/client_actor.go | Typed request context for the client ID. |
| internal/bounded_contexts/protocol/session/token_claims.go | MachineAccessTokenType identifies access tokens issued through client credentials. |
| internal/bounded_contexts/protocol/session/infrastructure/bus_access_token_generator.go | BusAccessTokenGenerator signs the machine token type. |
| internal/bounded_contexts/backoffice/scopes/application/get/{query,service}.go | Query carries the machine actor and its token scopes. Service checks the live grant and the actual parent of the scope. |
| internal/server/handlers/scopes/get_scope.go | GetScopeHandler passes the resolved actor to the query. |
| internal/server/route_providers/backoffice.go | Backoffice registers GET /v1/backoffice/scopes/:scope_id with the shared policy. |
| cmd/api/bootstrap/bootstrap.go and cmd/api/bootstrap/modules/backoffice.go | Bootstrap supplies the configured GAS audience and live grant check. |

The browser cookie path retains the configured origin checks and session validation. A valid machine bearer uses the signed token and the route policy, independent of Origin. The client aggregate stores no origin or transport preference. The protocol token discriminator is required on the machine path, so clients obtain a newly issued access token after rollout. Existing browser bearer authentication retains its allowed-origin policy.

## Alternatives considered

Giving a machine a synthetic user role would reuse today's middleware but would give subscription membership the wrong meaning. Applying scope middleware to all current sessions immediately would interrupt frontend actions before their tokens carry the required grants. Enforcing the policy operation by operation allows each route to ship with its issuance path and access tests.

## Consequences

The eight permissions in ADR-019 cover its resource-management use cases. Other backoffice operations need their own policy before they can accept limited clients. The frontend keeps its OIDC-only seed grants until a reviewed workflow requires more. Moving a frontend action to scoped authorization requires coordinated changes to grants, token issuance and API enforcement.

## Plan

1. Inventory route, actor, required scope and target check, starting with client and scope management. Keep login, refresh and bootstrap under their dedicated authentication policies.
2. Implement and verify the machine token profile and actor resolution first. Exercise issuance and API calls end to end with a read-only manager. Verify that writes, another PR in the same subscription, an identity-only token and a token for another audience are rejected.
3. For each human-facing operation, verify cookie login and refresh, reduced grants, insufficient role and cross-subscription access before enforcing the required scope. Retire the legacy policy for that operation at cutover.

## Still open

Define the frontend scope request contract and the policy for additional machine routes. ADR-019 owns the catalog, provisioning and client-to-resource binding.
