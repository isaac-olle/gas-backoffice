# 0006 — Keep the outbox as an outgoing buffer

Status: Accepted

## Context

The previous design kept an event in the outbox and scheduled another delivery after the consumer recorded a failure. That made the outbox responsible for both outgoing work and failed deliveries. Persistent handler errors could keep events in the outgoing buffer indefinitely.

## Decision

1. The outbox supplies one pending event using `FOR UPDATE SKIP LOCKED`. The consumer receives the existing event `Primitives` for row metadata and the original JSON payload. The outbox removes the row when the consumer completes its handling transaction.
2. The consumer dispatches the event within a savepoint. If decoding or dispatch fails, the consumer rolls back subscriber writes and passes the metadata, original JSON and error to `FailedEventsRepository`. The failed record preserves the payload even if the current consumer cannot decode it.
3. If the consumer stores a failed event, its failed record and removal from the outbox commit together. The consumer does not automatically reprocess entries in `failed_events`. If it cannot store the failure or complete the transaction, the event remains in the buffer for recovery.

## Alternatives considered

- Keeping failed events on a timed retry schedule in the outbox mixes the two responsibilities and leaves permanent failures in the outgoing buffer.
- Removing the event before the consumer stores it creates a crash window in which the full event can be lost.

## Consequences

The outbox stores outgoing work. The failed-events repository stores the complete failed message and the error for investigation. This replaces the retry schedule and attempt tracking from [ADR-003](0003-acknowledge-outbox-events-after-delivery.md). The successful-delivery transaction and source of truth for login authorization described there still apply.

Apply the `failed_events` migration before running the consumer. The new design removes the uncommitted `outbox_retry` migration from the source tree.

## Verification

`golangci-lint run ./...` and `go test ./...` passed. The PostgreSQL integration test for rolling back subscriber writes and saving the original failure payload atomically with outbox removal compiles. Running the test requires a migrated PostgreSQL database.
