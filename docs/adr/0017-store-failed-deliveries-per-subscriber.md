# 0017 — Store failed event deliveries per subscriber

Status: Proposed

## Context

`events.failed_events` previously stored one row per event and collected failed subscriber IDs in an array. This made a failed delivery a shared record: retrying or updating one subscriber's failure also modified the event-level record used by the others. The table is currently empty, so its key and row shape can change without migrating live records.

## Decision

1. Store one row per `(event_id, subscriber_id)` in `events.failed_events`. Each row represents one terminally failed delivery and carries the event payload, author metadata, cause and timestamps. The composite primary key makes that delivery independently addressable.
2. Remove `pending_subscriber_ids`. A failed subscriber is represented by its own row rather than membership in an event-level array.
3. Keep `subscriber_errors` as the attempt history for failures that cause an in-memory retry. `failed_events` remains the terminal recovery record after retries are exhausted.

## Alternatives considered

- One row per event with a `pending_subscriber_ids` array couples independent subscriber deliveries and requires array updates to record or recover one subscriber.
- A separate child table for failed subscribers avoids repeating event data, but adds a join to read the event and delivery together. The simpler per-delivery row is preferred for the current recovery flow.

## Consequences

Several failed subscribers duplicate the event payload, but each delivery can be pulled, retried and resolved independently. The unique event ID is no longer the row key by itself; callers must identify a failed row by both event and subscriber. The migration assumes `events.failed_events` has no live rows, as confirmed by the user; it changes the schema without a data backfill.

ADR-006's event-level failed record description is superseded by this decision. The proposed recovery flow in ADR-016 must pull and dispatch each failed delivery by its subscriber ID.

## Still open

- The application use case and repository `Pull` operation that recover these rows are not implemented by this ADR.
- The current design deletes outbox rows before subscriber delivery; crash recovery between pull and dispatch remains a separate concern.
