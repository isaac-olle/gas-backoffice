# 0003 — Acknowledge outbox events after delivery

Status: Accepted

[ADR-006](0006-keep-outbox-as-an-outgoing-buffer.md) supersedes this ADR's retry
schedule, failed-delivery bookkeeping and related migration instructions.

## Context

The outbox used to commit deletion of a batch before handing the events to in-memory workers. A crash or exhausted retries could lose a membership revocation after the membership change had already committed. Login issued tokens from the asynchronous membership projection, which could then retain a revoked permission.

## Decision

1. Claim one due event with `FOR UPDATE SKIP LOCKED` and run its subscribers sequentially in the same PostgreSQL transaction. Commit their database writes and the event deletion together. An interrupted transaction keeps the event available for another delivery.
2. Roll back failed subscriber writes to a savepoint and schedule the event for another attempt after 30 seconds. Other pending events remain eligible for delivery.
3. Use current memberships from `subscription_members` when issuing tokens at login and on refresh. Authorization at issuance no longer depends on the asynchronous projection.

## Alternatives considered

- Deleting after placing the event on a worker queue would still allow loss before the worker finishes.
- Running subscribers outside the acknowledgement transaction would require durable deduplication for subscriber writes that completed before an interruption.

## Consequences

Delivery holds one connection and one outbox row lock until the subscribers finish. PostgreSQL subscribers must use the transaction carried in the context. A failing event remains in the queue and is logged on every retry. Multiple consumers and delayed retries can process events in a different order from insertion.

Apply the `outbox_retry` migration before starting the updated consumer. Stop the old consumers during rollout so they cannot claim events using the previous deletion behavior. Tokens already issued keep their original claims until expiry.

## Verification

`golangci-lint run ./...` and `go test ./...` passed. The PostgreSQL integration tests for outbox rollback, acknowledgement and login authorization compile. Running them and verifying the migration requires a migrated test database.

## Follow-up — Record failed deliveries

The consumer delegates to `FailedEventsRepository`, which stores one row per
failed event in `events.failed_events`. The outbox holds the delivery transaction
open while the consumer records the result. Recording the error and scheduling a
retry commit together. Each subsequent failure
increments the attempt count and replaces the last error. Successful delivery
sets `resolved_at` in the acknowledgement transaction and preserves the
failure record. Apply the `failed_events` migration before starting this version
of the consumer.
