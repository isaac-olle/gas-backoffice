---
name: route-providers-by-context
description: Organize or refactor HTTP route providers in gas-backoffice so each bounded context has one provider and private route registration methods for its modules.
---

# Route providers by bounded context

Use this skill when adding routes or reorganizing route providers. Keep one public `RouteProvider` implementation per bounded context. Put its provider type, constructor, `Register` method, and private module registration methods in one file under `internal/server/route_providers/`.

For example, the backoffice provider owns `/v1/backoffice` and delegates registration to private methods for modules such as users, subscriptions, identity providers, and logs. The protocol provider owns its protocol paths. Keep development or operational routes such as seed separate when they do not belong to an application bounded context.

## Structure

- Name the provider after its bounded context, such as `Backoffice` or `Protocol`. Implement the shared `RouteProvider` interface and expose a constructor for its injected dependencies.
- Keep `Register(root)` focused on the context base path and composition of module registrations. Use one private method per module or cohesive route group, such as `registerUsers` or `registerSubscriptionResources`.
- A private module method receives the Gin group at which its routes are mounted and accesses shared provider dependencies through the receiver. Keep handlers, command/query dispatch, and middleware construction at the route boundary.
- Avoid splitting a bounded context into multiple provider files by endpoint, aggregate, or HTTP verb. Keep genuinely distinct bounded contexts in separate providers, even when they share the server.

## Preserve route behavior

Before moving or changing route code, record each route's HTTP method, full path, handler, and middleware chain. Preserve route paths, request and response contracts, and authorization behavior through the refactor.

- Preserve the order in which route groups are created and middleware is attached. Gin group middleware applies to routes registered after it is added, so moving a registration call can change which routes are protected.
- Keep authentication, system-role checks, tenant or subscription authorization, path parameter parsing, ownership checks, and handler execution at their existing effective positions. Follow the project middleware ordering and route-specific exceptions in [AGENTS.md](../../../AGENTS.md).
- Keep separate origin policies separate. For example, browser login navigation may be mounted outside the API's allowed-origin group, while callback, refresh, CSRF, and logout routes use the cookie-origin policy.
- Keep resource creation paths scoped by their parent boundary. Existing resources continue to be addressed by their own IDs and use the established ownership checks.
- Do not move application logic into route providers. Providers compose HTTP paths, middleware, and handlers.

## Register providers

The composition root constructs one provider per bounded context and passes providers to the server. Keep that wiring explicit in [bootstrap](../../../cmd/api/bootstrap/bootstrap.go). The server should remain unaware of individual module routes.

When adding a bounded context, add its provider to the server's provider list and keep its route surface under the context's own base path. Protocol routes retain protocol-defined paths such as `/oidc`; data APIs retain the `/v1` prefix.

## Verify the refactor

Compare the registered method/path pairs and effective middleware chains before and after the change. Inspect route construction carefully for group middleware attached before or after route registration. Run the server route and handler tests relevant to the changed context, then the project's Go checks when requested or required by the task.

See the current [Backoffice provider](../../../internal/server/route_providers/backoffice.go), [Protocol provider](../../../internal/server/route_providers/protocol.go), and [server route registration](../../../internal/server/server.go).
