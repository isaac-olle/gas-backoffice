# 0006 — Keep the outbox as an outgoing buffer

Status: Superseded by ADR-017

## Context

The previous design kept an event in the outbox and scheduled another delivery after the consumer recorded a failure. That made the outbox responsible for both outgoing work and failed deliveries. Persistent handler errors could keep events in the outgoing buffer indefinitely.

## Decision

1. The outbox removes and returns one pending event in a single `DELETE … RETURNING` statement. `FOR UPDATE SKIP LOCKED` prevents concurrent workers from taking the same row.
2. The repository decodes the JSON and reconstructs the typed event through the builder registry. If either step fails, it reports a corrupt event after the row has been removed. The consumer publishes reconstructed events to the in-memory bus.
3. The in-memory bus submits subscriber calls to a shared worker pool. The pool limits concurrent subscriber calls and queues pending tasks in memory. The bus retries only the failing subscriber, outside the worker between attempts. Once all subscribers finish, the bus stores any terminal failures for the event through `FailedEventsRepository`. Events and subscribers can complete in a different order from the one in which they were scheduled.
4. If a subscriber fails, writes from other subscribers stay committed. A crash after the event is removed, or a failure to write the failed record, can lose the event. The bus does not automatically reprocess entries in `failed_events`.

## Alternatives considered

- Keeping failed events on a timed retry schedule in the outbox mixes the two responsibilities and leaves permanent failures in the outgoing buffer.
- Wrapping the delivery in a database transaction would keep the event available on rollback, at the cost of coupling the queue and subscriber writes.

## Consequences

The outbox stores outgoing work. The failed-events repository stores the complete failed message and the error for investigation. This replaces the retry schedule, attempt tracking and delivery transaction from [ADR-003](0003-acknowledge-outbox-events-after-delivery.md). Its source of truth for login authorization still applies.

Apply the `failed_events` migration before running the consumer. The new design removes the uncommitted `outbox_retry` migration from the source tree.

## Verification

The PostgreSQL integration test covers storage of the failed event primitives and checks that earlier subscriber writes stay committed. Running it requires a migrated PostgreSQL database.
