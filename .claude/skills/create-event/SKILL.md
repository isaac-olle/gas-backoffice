---
name: create-event
description: Create or change a domain event in gas-backoffice, its builder, its handlers and where it lives. Use when an aggregate must record a new event, an event moves between bounded contexts, or a reaction to an event is added.
---

# Create a domain event

An event states a fact an aggregate already changed. Start from the aggregate behavior method that records it and a sibling event, then follow it through the builder registry, the outbox and a handler.

## Where it lives

- Events are in `internal/shared/events/<bc>/`, **one folder per bounded context that emits events**: today `backoffice`, `user_manager`, `protocol` and `security`. The folder is named after the context that owns the aggregate, not after the context that first reacted to it. `audit` only consumes events and has no folder; create `events/audit/` when an audit aggregate records its own.
- One file per event (`scope_created.go`) holding the type constant, the struct, `NewXxx(...)` and `Type()`. The builders of a folder live in its `builders.go` (an event that needs a custom builder may keep it in its own file).
- Type string: `"<bc>.<aggregate>.<past_verb>"`, for example `"user_manager.subscription.member_added"`. The prefix is the folder's bounded context. A persisted event is identified by this string, so changing it breaks pending outbox rows and failed deliveries; moving an event to another context is a breaking change that needs a data plan or a recreated database.

## Shape

- Embed `event.BaseEvent`, build it with `event.NewEvent(aggregateId, Type, external, data, aggregateName)`. `Data` holds only what a consumer needs to react without reloading the aggregate, using snake_case keys.
- **An event carries no author.** The author never appears in the event struct, its `Data` or `event.Primitives`. It travels as outbox transport metadata (`author_id`/`author_role` columns, restored into the delivery context) and only for user-manager requests. Backoffice and security are called by machine clients and their events have no author. Data that is about the domain, such as the owner of a deleted user, is allowed but is named for what it is.
- Register the builder in `cmd/api/bootstrap/modules/event_builders.go` with `registry.Register(<pkg>.<Name>Type, <pkg>.New<Name>Builder())`. A missing registration makes the outbox row corrupt when it is read.

## Recording and publishing

- The aggregate behavior method calls `Record(events.NewXxx(...))`. Reconstruction (`FromPrimitives`) never records. See [aggregate-root](../aggregate-root/SKILL.md).
- The service publishes after persistence succeeds: `eventBus.Publish(ctx, aggregate.PullDomainEvents())`. See [create-use-case](../create-use-case/SKILL.md).

## Handling

- A reaction is a handler in the module that reacts, `application/_event_handlers/<action>_on_<event>.go`, with `Handle(ctx, events.Xxx) error`, registered with `event.NewInMemorySubscriber[events.Xxx](h.Handle)`. Keep subscriber names stable: failed-delivery storage is keyed by them.
- A handler that changes another aggregate goes through Finder, behavior method and `Repository.Save()`. Projections maintained this way are described in [AGENTS.md](../../../AGENTS.md).
- Go skips directories starting with `_` in `./...`; run handler tests by their explicit path.

## Verify

Add a unit test per handler and a service test that asserts the event recorded. Run `go build ./...`, `go vet -tags integration ./...`, the handler packages by path, and `golangci-lint run ./...`.
