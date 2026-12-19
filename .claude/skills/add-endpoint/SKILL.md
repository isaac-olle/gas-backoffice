---
name: add-endpoint
description: Add or change an HTTP endpoint in gas-backoffice, including its application use case, handler, bounded-context route provider, authorization, and affected API examples.
---

# Add an endpoint

Use this skill when adding an HTTP route or changing an endpoint's method, path, request, response, or access rules. First establish which bounded context and module own the operation, who calls it, and the intended HTTP contract. Follow a neighboring endpoint through handler, application use case, bootstrap, and tests before choosing the implementation.

## Define the contract and operation

- Follow the endpoint path and HTTP method conventions in [AGENTS.md](../../../AGENTS.md). Data API paths use `/v1`. Existing resources are addressed by their own IDs. Creation of backoffice resources uses client-generated IDs and a `PUT` path that includes its parent context. Protocol paths follow their protocol.
- Keep requests and responses compatible with existing consumers unless the requested change explicitly changes the contract. Use snake_case JSON for project-defined API data.
- For backoffice configuration operations, route writes through a command and reads through a query. Preserve protocol exchange semantics when a standard requires a single operation to change state and return a result. Read [create-use-case](../create-use-case/SKILL.md) when implementing the application operation.
- Keep authorization decisions in the application policy and domain behavior so the use case remains protected for callers beyond HTTP. Route middleware provides the route's authentication, role, subscription, and path-ID gates. Read [tenancy-boundary](../tenancy-boundary/SKILL.md) when tenant ownership or membership affects access.

## Implement the handler

Create one handler per action in the owning aggregate's handler package. Follow the existing handler template with `Execute`, `Success`, and `Default`, and dispatch through the injected `CommandExecutor` or query bus. Keep HTTP parsing and response formatting in the handler. Read path IDs from the typed context accessors injected into the handler. Do not duplicate use-case decisions in the handler.

Choose status codes according to the project contract: create returns `201` without a body, other commands return `204`, and reads return `200` with their result, unless a protocol contract specifies otherwise.

## Register the route

Register the route in the provider for its bounded context. The current [Backoffice provider](../../../internal/server/route_providers/backoffice.go) has one private registration method per module. The [route-provider convention](../route-providers-by-context/SKILL.md) describes how to extend it. Keep separate bounded contexts in separate providers, and keep operational routes such as seed separate when they do not belong to an application context.

Before adding middleware, inspect the route's actual ownership and neighboring routes. Preserve the effective order and scope of middleware groups. Depending on the route, this can include authentication, system role, subscription membership, path parameter parsing, ownership, or system-resource checks. Middleware placement in Gin matters: group middleware only applies to routes registered under that group. Do not add a check solely because another route uses it.

## Update consumers and verification

- Update `deploy/gas.postman_collection.json` when the collection covers the endpoint or its request/response contract changes. Use Postman's `:param` notation for path parameters, add variables, and assert the endpoint's actual status. Store returned IDs only when later requests in that collection flow consume them.
- Add or change a backoffice scope in the seed data used by `scripts/seed.sh` only when the endpoint introduces a new authorization scope that callers must receive. Follow existing resource/action naming. Do not add a seed scope for endpoints protected by an existing scope or role.
- Update relevant API or client documentation when the public contract changes.
- Add or update handler or application tests for behavior changed by the endpoint. Cover authorization and invalid path/body inputs where applicable. Run the affected Go checks and the repository checks required for the change.

For OAuth2 or OpenID Connect responses, follow the protocol's specified field names and status behavior rather than the backoffice JSON conventions.
