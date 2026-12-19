---
name: core-coordination
description: Review or change the application's core wiring and coordination code in gas-backoffice, including bootstrap, buses, event delivery, transactions, routes, and shared middleware.
---

# Core coordination code

Use this skill when work touches the code that wires modules together or determines how requests, commands, transactions, events, failures, and shutdown move through the application. These files are critical because a small change can alter behavior across bounded contexts without changing any individual use case.

Apply especially careful engineering to this code. The user explicitly wants strong programming patterns here: clear ownership of responsibilities, small cohesive components, explicit contracts, dependency injection through the composition root, controlled side effects, and predictable error and lifecycle handling. Prefer these patterns more rigorously here than in ordinary feature code, while following the repository's established architecture rather than importing a pattern for its own sake.

## Core file map

### Composition root and module wiring

- `cmd/api/bootstrap/bootstrap.go`: application assembly, shared instances, bus construction, server setup, outbox startup, and shutdown order.
- `cmd/api/bootstrap/modules/*.go`: bounded-context composition and registration. In particular:
  - `subscriber_registration.go`: registers subscribers with the shared registry. Bootstrap constructs the failover chain.
  - `event_builders.go`: event type to event builder registration for persisted outbox payloads.
  - `backoffice.go`, `protocol.go`, `security.go`, `backoffice_logs.go`: module dependencies, handlers, subscribers, and bus registrations.
- `cmd/api/main.go`, `internal/server/server.go`, `internal/server/route_registrar.go`: process entry, HTTP server lifecycle, and route-provider registration.

### Command/query execution and transactions

- `internal/shared/buses/command/{bus.go,command.go,handler.go,command_executor.go}` and `internal/shared/buses/command/infrastructure/*.go`: command contracts, dispatch, command execution facade, and transactional decoration.
- `internal/shared/buses/query/{bus.go,query.go,handler.go}` and `internal/shared/buses/query/infrastructure/*.go`: query contracts and dispatch.
- `internal/shared/persistance/{unit_of_work.go,infrastructure/transaction.go,infrastructure/postgres_unit_of_work.go}`: unit-of-work contract, transaction context, and transaction ownership/reuse.
- Repository transaction participation in `internal/shared/persistance/infrastructure/postgres.go` is part of the same behavior boundary.

### Events and failure handling

- `internal/shared/buses/event/{contracts.go,event.go,base_subscriber.go,builder_registry.go,primitives.go,outbox_message.go}`: event and subscriber contracts, persisted representation, and builder registry.
- `internal/shared/buses/event/application/outbox/consumer.go`: polling and handoff from the outbox to the delivery bus.
- `internal/shared/buses/event/infrastructure/{outbox_event_bus.go,in_memory.go,in_memory_subscriber_sender.go,subscriber_registry.go}` and `internal/shared/buses/event/infrastructure/failover_strategies/*.go`: publish, subscriber scheduling, retries, terminal failure, and shutdown behavior. The in-memory bus owns subscriber selection and failure policy; the separate sender executes one attempt and tracks its lifecycle.
- `internal/shared/buses/event/infrastructure/persistance/{outbox_repository.go,failed_events_repository.go,subscriber_errors_repository.go}`: durable outbox and failure records.
- `internal/shared/events/<bounded-context>/*.go`: event schemas, event type constants, payloads, and builders. Changing these can affect stored events and every subscriber.
- Every registered `application/_event_handlers/*.go` is a behavior-changing integration point, even though it is owned by a bounded context rather than the shared event infrastructure. Trace each affected subscriber before changing event semantics.

### HTTP coordination and shared request behavior

- `internal/server/route_providers/*.go`, `internal/server/route_registrar.go`, and `internal/server/server.go`: route grouping, provider registration, and server-wide middleware.
- `internal/server/middlewares/{handler.go,handler_chain.go,http_error.go,request_id.go,authentication.go,session_authentication.go,role_middleware.go,subscription.go}` and `internal/server/middlewares/{authenticators,path_params,subscription}/*.go`: handler execution, error conversion, identity/access context, and shared request processing.
- `internal/shared/app_errors/*.go`, `internal/shared/app_errors/error_managers/*.go`, and `internal/shared/app_errors/error_presenters/*.go`: global error mapping, logging, persistence, and protocol-specific presentation.
- `internal/shared/graceful_shutdown/*.go`, `internal/shared/workers/*.go`, and `internal/shared/logger/*.go` are shared lifecycle/runtime dependencies; changes can affect delivery and shutdown across modules.

## Change rules

- First identify the behavior being changed and trace its path through registration, execution, persistence, and failure handling. Read the relevant contracts, implementation, composition-root wiring, and focused tests before editing.
- Design the change around explicit responsibilities and contracts. Keep orchestration separate from domain behavior, keep infrastructure behind its existing ports, and make lifecycle/state transitions visible rather than implicit. Avoid hidden context dependencies, global mutable state, duplicated policy, and clever control flow.
- Prefer simple, composable coordination: one component owns each decision; decorators and strategies have clear boundaries; registration is centralized; transaction ownership is unambiguous; errors are propagated with context. Add an abstraction only when it removes real coupling or clarifies a stable responsibility.
- Keep changes narrow. Do not combine a requested fix with a redesign, broad cleanup, new abstraction, or unrelated pattern changes. Do not move responsibilities between layers unless the task calls for it.
- Preserve runtime semantics unless the request explicitly changes them. In particular, do not silently change transaction boundaries, command/query dispatch, event ordering, subscriber selection, retry counts, retry delay, failure recording, event identity, outbox acknowledgement, route/middleware order, error status mapping, or shutdown behavior.
- Treat an event schema or builder change as a compatibility change: inspect persisted outbox payloads, all consumers, and rollout/replay implications. Keep event builders registered in the composition root.
- Treat subscriber registration as behavior: IDs must remain unique, event types must match, and each subscriber should be registered exactly once. Do not add a subscriber or change its event scope without tracing its side effects.
- Treat retry and failure paths as one chain. Follow both scheduling errors and subscriber errors through `ManageEvent`, callbacks, terminal failover, and shutdown. Cleanup of retry state must remain safe if multiple nested paths request it.
- When changing transaction/event interaction, trace the full write path: command bus → unit of work → repository write → outbox insert → commit → consumer → subscriber. Preserve atomicity and transaction ownership unless deliberately changing that contract.
- If a requested change appears to require a broader behavior or compatibility change, explain the concrete impact and ask before making that broader change. Do not bury it in an implementation diff.
- Use existing architecture guidance in `AGENTS.md` and the relevant ADRs. An ADR records a decision; it does not authorize silently replacing the accepted design.

## Review checklist

Before finishing a core coordination change, be able to state:

1. Which runtime path changed, from entry point through final side effect?
2. Which bounded contexts, subscribers, or routes can observe the change?
3. What happens on success, returned error, panic, retry, duplicate delivery, cancellation, and shutdown, as applicable?
4. Which existing tests cover those paths, and what focused verification was performed?
5. Whether any event, HTTP, persistence, transaction, or operational contract changed and which ADR/docs need updating.

For core files, tests should focus on observable behavior and failure paths, not only helper implementation. Run the repository-prescribed checks when permitted and relevant. Report unverified delivery, transaction, or rollout assumptions explicitly.
