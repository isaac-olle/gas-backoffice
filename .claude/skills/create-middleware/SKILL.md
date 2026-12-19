---
name: create-middleware
description: Create or change a Gin middleware in gas-backoffice after identifying whether the behavior belongs to request infrastructure, route authorization, typed path parsing, handler adaptation, or transactional orchestration.
---

# Create a middleware

Use this skill when adding or changing request-wide or route-level behavior in `internal/server/middlewares/`. First identify the concern it solves and inspect its callers, route placement, and tests. The project calls several different things middleware, so distinguish a Gin request middleware from the handler adapter and transactional handler chain.

## Choose the right boundary

- **Server-wide request behavior** runs for most routes. Examples include [request IDs](../../../internal/server/middlewares/request_id.go), [CORS](../../../internal/server/middlewares/cors.go), [request-size limits](../../../internal/server/middlewares/limit_request_body.go), [Gin logging](../../../internal/server/middlewares/gin_logger.go), and [central error presentation](../../../internal/server/middlewares/http_error.go). Register these in [server setup](../../../internal/server/server.go).
- **Authentication** extracts bearer or cookie credentials, validates them through the authentication use case, and places typed author, auth context, session, picture, or scopes into the request context. [Authentication](../../../internal/server/middlewares/authentication.go) selects an authenticator based on request credentials and origin. Keep token extraction strategies under `middlewares/authenticators/`.
- **Route authorization** gates a route by global role, OAuth scope, subscription membership, or a seed token. Examples include [role checks](../../../internal/server/middlewares/role_middleware.go), [scope checks](../../../internal/server/middlewares/scope_middleware.go), [subscription checks](../../../internal/server/middlewares/subscription.go), and [seed authentication](../../../internal/server/middlewares/seed_token.go). Apply them in the bounded-context route provider where their protected route group is defined. Keep resource-specific business authorization in the application policy and domain behavior so non-HTTP callers receive the same protection.
- **Path parameter parsing** validates an ID and stores the typed ID in the request context. These small middlewares live in `middlewares/path_params/`. They validate syntax only. They do not load a resource or authorize its owner.
- **HandlerMiddleware** adapts the project's `Handler` template to `gin.HandlerFunc`. It dispatches `Execute`, passes errors to Gin, and calls `Success` or `Default`. [Handler adapter](../../../internal/server/middlewares/handler.go)
- **HandlerChain** runs multiple handlers inside one PostgreSQL transaction. It is an application execution wrapper, not a general request policy middleware. [Handler chain](../../../internal/server/middlewares/handler_chain.go)

If the proposed behavior is an invariant, ownership rule, or use-case decision, put it in the domain or application layer and use middleware only as an early HTTP gate.

## Implement a Gin middleware

Expose a constructor or function returning `gin.HandlerFunc`. Capture immutable configuration in its closure, and read request-specific data from `*gin.Context`.

- On success, prepare only the context or headers the next stage needs, then call `c.Next()`.
- On rejection, attach a typed `AppError` with `c.Error(err)`, call `c.Abort()`, and return. `HttpError` runs after downstream handlers and presents the recorded error. Do not write a second response body in an authorization middleware.
- Use `c.AbortWithStatus` for direct protocol or transport responses that intentionally bypass the centralized error presenter, such as a CORS preflight or an oversized request.
- To pass a typed value downstream, derive a context with the project's typed context helper and replace the request with `c.Request.WithContext(ctx)`. Use the typed ID accessors rather than reparsing the raw path value in handlers.
- Call `c.Next()` exactly where downstream execution belongs. A middleware that measures or logs the final status may do work after `c.Next()`, as `NewGinLogger` does.

Do not silently treat missing authentication as an empty principal. Preserve explicit endpoint semantics where they intentionally allow an absent session, such as idempotent logout in [SessionAuthentication](../../../internal/server/middlewares/session_authentication.go).

## Place it in the route chain

The server installs request ID and HTTP error handling around route providers. A typical protected backoffice route then establishes authentication, role, subscription context, typed path parameters, and handler execution as needed. This is a guide to inspect the effective route, not a mandatory list: public protocol endpoints, cookie-auth callbacks, seed endpoints, and existing-resource routes have different requirements.

Gin group middleware applies according to when routes are registered. Inspect the provider's registration order before moving or adding a `.Use()`. Prefer a route-group boundary that covers exactly the intended routes. Use [route-providers-by-context](../route-providers-by-context/SKILL.md) when changing route organization. For membership and tenant ownership rules, also read [tenancy-boundary](../tenancy-boundary/SKILL.md).

## Tests and verification

Add focused middleware tests in the same package or the existing package test directory. Use `gin.New()`, an HTTP test request, and a downstream handler to verify both sides of the contract:

- valid input reaches the next handler with the expected context/header;
- invalid or missing input aborts before the handler and records or returns the intended error/status;
- route-specific policy permits and rejects the expected roles, scopes, or memberships;
- middleware that runs after downstream execution observes the final response state.

For changes to authentication, session, role, scope, subscription, or path-ID behavior, update existing middleware tests and relevant route/handler tests. Run the affected Go packages and required repository checks.
