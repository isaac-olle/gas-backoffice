# 0004 — Cascade soft deletes with domain events

Status: Accepted

## Context

Subscriptions own clients and protected resources. Protected resources own scopes and signing key pairs. Clients own secrets and assertion keys. PostgreSQL soft deletion updates a timestamp, so dependent rows remain active until their owning modules act. Previously a protected resource deletion disabled its scopes while leaving the scope rows active for repository lookups.

## Decision

1. System administrators can soft delete a non-system subscription. Persist the deletion and enqueue `SubscriptionDeleted` together.
2. Each owning module queries its active children, records each child's `Deleted` event and soft deletes the row. The outbox commits the child deletions and their events together. Subscription deletion cascades to clients and protected resources. Protected resource deletion cascades to scopes and key pairs. Client deletion cascades to secrets and assertion keys.
3. Inserts take a shared lock on their active parent. This lets a concurrent insert finish before the parent deletion, so the cascade includes it, or rejects the insert after the parent has been deleted. Follow-up projection events can complete when their target was already deleted.

## Alternatives considered

- Foreign key cascades apply to physical deletion. They would also bypass each aggregate's deletion event.
- Synchronous deletion of the entire graph in the subscription command would couple that command to every dependent repository.

## Consequences

The HTTP response confirms the subscription deletion and the durable outbox write. Descendant deletion follows asynchronously. Disabled scopes are included. User accounts and membership records remain for historical reference. A deleted subscription is omitted from membership claims when a token is issued.

## Verification

`golangci-lint run ./...`, `go test ./...` and the explicitly selected event handler tests passed. The PostgreSQL cascade integration test compiles and requires a migrated test database to run.

## Follow-up — Make deletion state explicit in SQL searches

Every standard search of a soft-deletable table filters active rows with
`deleted_at IS NULL`. When a caller needs to distinguish a soft-deleted row
from an absent row, use an explicit lookup that includes deleted rows and
selects `deleted_at IS NOT NULL AS is_deleted`. PostgreSQL returns the row and
its deletion state in one query.

Scope projection handlers use the protected resource Finder with this lookup.
A soft-deleted resource needs no projection update. If the row is absent or
the query fails, the Finder returns an error and the handler propagates it to
the consumer. The consumer records the full failed event in `events.failed_events`
under the delivery policy in [ADR-006](0006-keep-outbox-as-an-outgoing-buffer.md).
