---
name: create-use-case
description: Create a Go use case in a gas-backoffice module's application directory. Use for commands, queries, directly invoked protocol services, and application reactions to domain events.
---

# Create a use case

Identify the module that owns the decision, what invokes it, and what the caller needs back. Start in `internal/bounded_contexts/<bc>/<module>/application/` and trace a sibling from its caller through bootstrap to its service and tests.

Use CQRS for configuration operations: dispatch writes as commands and reads as queries. For an OAuth or OpenID Connect use case, start with the exchange the standard defines. These standards specify what the client sends and receives independently of how the server organises commands and queries. A single exchange can require both a state change and an immediate result.

For example, exchanging an authorization code consumes the code and returns tokens in the same request. The grant handler saves the consumed session inside its unit of work, then generates the token response after that succeeds. When splitting an exchange into a command and a follow-up query would change its semantics, keep it as one directly invoked application operation. Preserve the domain checks and transaction boundary inside that operation. [Authorization code grant](../../../internal/bounded_contexts/protocol/session/application/token/flows/authorization_code_grant.go)

| Trigger | Where to implement it | Example |
|---|---|---|
| Configuration write | `<action>/command.go` and `service.go` | [Create a scope](../../../internal/bounded_contexts/backoffice/scopes/application/create) |
| Read, list, or verification dispatched on the query bus | `<action>/query.go` and `service.go` | [Get a client](../../../internal/bounded_contexts/backoffice/clients/application/get), [verify a secret](../../../internal/bounded_contexts/security/client_secrets/application/verify_secret) |
| Direct protocol operation | `<action>/service.go` with the inputs and result required by its caller | [Publish the JWK set](../../../internal/bounded_contexts/protocol/jwks/application/get_jwks), [exchange a token](../../../internal/bounded_contexts/protocol/session/application/token) |
| Reaction to a published event | `_event_handlers/<action>_on_<event>.go` in the reacting module | [Project a created scope onto its parent](../../../internal/bounded_contexts/backoffice/protected_resources/application/_event_handlers/add_scope_id_on_scope_created.go) |

Preserve the dispatch and result contract when extending an existing flow. Backoffice login and refresh already use the query bus to return session results while persisting state. For those flows, check the service's own persistence guarantees. Only dispatch through the transactional command bus supplies its unit of work. [Session exchange](../../../internal/bounded_contexts/user_manager/auth/application/create_session)

## Define the entry point

- Name a bus-backed action package with a verb in snake case. In `command.go` or `query.go`, define the private input fields, `NewCommand` or `NewQuery`, and `Type()`. Use a unique typed constant following the module's existing namespace, such as `command.backoffice.scope.add_allowed_client`. Keep the handler and its constructor in the same file.
- For a protected operation, carry the authenticated author explicitly in the command or query. Obtain it at the authenticated boundary and pass it to the service on the request. Keep the bus handler thin. Delegate with `command.Process[*Command, context.Context](ctx, cmd, h.service.Action)` or `query.Process[*Query, context.Context](ctx, qry, h.service.Action)`. The command method returns `error`. The query bus expects `(any, error)`; return the concrete result the caller dispatches for.
- For a direct protocol step, inject the service into its caller and use a typed method signature. If the operation extends an existing dispatch point, implement its strategy. Client authentication selects the first matching `Method.CanProcess` in registration order. Token exchange selects a `GrantTypeHandler` by `Supports` and delegates to its flow. Preserve the flow's unit of work when a state transition must commit atomically. [Authentication methods](../../../internal/bounded_contexts/protocol/session/application/authenticate_client), [grant flows](../../../internal/bounded_contexts/protocol/session/application/token/flows)

## Implement the service

Keep orchestration in `service.go`. Inject its dependencies via `NewService`. Use the module's contracts, finders and domain services. For a decision involving another aggregate, request the needed facts through a module-owned projection. Supply concrete adapters in bootstrap.

When a use case needs a new setting or catalog whose source is undecided, apply [choose-value-source](../choose-value-source/SKILL.md) before wiring it.

Group the service into **New → Get → Check → Set → Publish**. Omit unused blocks. Keep a check before a dependent lookup when authorization controls whether that lookup may run.

1. **New.** Group constructors for IDs and values derived from the request before the first lookup. Reuse typed inputs. Let each value object's constructor validate its own format.
2. **Get.** Use a Finder for a required aggregate and load it once. Use a repository lookup when absence is an expected branch. For creation, let the atomic insert settle ID collisions.
3. **Check.** Delegate every business decision to the domain. Give the aggregate the facts it needs and call its `EnsureXxx` method. Keep invariants specific to a mutation inside the behavior that performs it. For new shared rules, follow [domain-services](../domain-services/SKILL.md). Existing checkers such as `DuplicateNameChecker.Check` have their own contracts. For subscription access, call `authorizer.Check(resource, author)`; the authorizer owns the role policy and the resource implements `EnsureSubscriptionAccess`. Reading aggregate getters or `ToPrimitives()` to compare roles, ownership or lifecycle fields in the service duplicates these rules. [Subscription authorizer](../../../internal/shared/domain_services/subscription_authorizer.go), [duplicate-name checker](../../../internal/bounded_contexts/backoffice/scopes/domain_services/duplicate_name_checker.go)
4. **Set.** Call the aggregate's behavior and save that same instance with its expected version. For creation, use the factory and `Insert` on a standard aggregate repository. For deletion, call the module's deletion operation. The aggregate records the events for its state change.
5. **Publish.** After a successful write, publish accumulated events once. Pass the same context to `eventBus.Publish(ctx, aggregate.PullDomainEvents())`. Propagate publication errors so the transactional command can roll back. For a soft delete, publish only for a newly applied deletion. [Scope deletion](../../../internal/bounded_contexts/backoffice/scopes/application/soft_delete/service.go)

For example, adding a client to a scope checks access to the scope before fetching the client projection. The service passes the projection's subscription ID to the scope. The scope decides whether the relation is allowed. [Relation mutation](../../../internal/bounded_contexts/backoffice/scopes/application/add_allowed_client/service.go)

```go
if err = scope.EnsureClientSubscription(client.SubscriptionId); err != nil {
	return app_errors.AddTrace(err)
}
scope.AddAllowedClient(clientId)
```

### Return errors at the boundary that understands them

- When a Finder, authorizer, checker or aggregate behavior returns an already classified `AppError`, propagate it with `return app_errors.AddTrace(err)` or `return nil, app_errors.AddTrace(err)`. This preserves its type, module code and cause while extending its trace.
- When a raw failure first acquires application meaning, construct the appropriate `AppError` using a code from the module's `error_messages.go`. Use `BadRequestError` for malformed request values. Match repository sentinels with `errors.Is`: duplicate IDs and stale versions map to `ConflictError`, and an unavailable required parent maps to `NotFoundError`. Wrap unexpected infrastructure errors with `InternalError(code).WithCause(err, false)`. Calling `AddTrace` on a raw error passes it through unchanged. [Finder error mapping](../../../internal/bounded_contexts/backoffice/scopes/domain_services/scope_finder.go), [AddTrace implementation](../../../internal/shared/app_errors/app_errors.go)

For a read, finish once the authorized result is available. A get returns the aggregate for the HTTP handler to convert with `ToPrimitives()`. A list applies the caller's visibility to both the page and its total. Verification may simply delegate to a verifier port and return its error. [List service](../../../internal/bounded_contexts/backoffice/clients/application/list/service.go), [pagination conventions](../paginate-list/SKILL.md)

## Implement an event reaction

Inject the dependencies into a handler with `Handle(ctx context.Context, evt <Event>) error`. Parse event IDs at entry. For a cached relation, load the target, invoke its projection behavior, and save with the version check. Updating that cache records no further event. For a cascade, the child module selects affected children, calls their deletion behavior and persists each deletion before publishing its events. Handle already-applied changes according to the reaction's replay semantics. Return unexpected lookup and write failures to the consumer. [Child deletion cascade](../../../internal/bounded_contexts/backoffice/scopes/application/_event_handlers/soft_delete_scopes_on_protected_resource_deleted.go)

Some reactions maintain a read model directly through its port, such as audit records or totals. Others invoke an existing use case in the same module. Reuse its creation rules when an event triggers the same business action. [Audit subscriber](../../../internal/bounded_contexts/audit/event_logs/application/_event_handlers/record_audit_event.go), [key-pair creation subscriber](../../../internal/bounded_contexts/security/key_pairs/application/_event_handlers/create_key_pair_on_protected_resource_created.go)

## Wire and verify

- Construct the adapters, finders, service and handler in the [bootstrap modules](../../../cmd/api/bootstrap/modules). Register `CommandType` with `cmdBus.Register` or `QueryType` with `qryBus.Register`. HTTP callers use `CommandExecutor.SingleExecution`, `MultipleExecution` for one atomic group, or `query.DispatchTyped[T]` for a typed read. Wire direct services and their strategies in `protocol.go`.
- Register a typed reaction with `RegisterInMemorySubscriber` and `event.NewInMemorySubscriber[Event](stableID, handler.Handle)`. Keep subscriber IDs stable across releases. When introducing an event type, register its builder so the outbox consumer can reconstruct it. [Security wiring](../../../cmd/api/bootstrap/modules/security.go), [event builders](../../../cmd/api/bootstrap/modules/event_builders.go)
- Exercise the service or handler from an external test package with the module's generated mocks and Object Mother fixtures. Assert the observable result, saved state and emitted events as applicable. Cover the failure branches introduced by the use case, including denied access, conflict, failed write without publication, or repeated delivery. [Service test and fixtures](../../../internal/bounded_contexts/backoffice/scopes/application/add_allowed_client)
- Follow [post-task-tests](../post-task-tests/SKILL.md) for verification. Run changed `_event_handlers` packages by explicit path when testing them, since Go's recursive package pattern skips directories beginning with an underscore.
