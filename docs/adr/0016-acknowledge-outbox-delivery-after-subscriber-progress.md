# 0016 — Acknowledge outbox delivery after subscriber progress

Status: Proposed

## Context

ADR-006 removes an event from the outbox before dispatch. A process exit between that write and delivery can lose the event. An entire-event retry can repeat committed subscriber effects, including audit and Backoffice counter updates.

## Decision

- Claim outgoing events with an expiring PostgreSQL lease. A subscriber's PostgreSQL changes and its completion checkpoint commit together. A stale claim cannot commit subscriber progress.
- Acknowledge the event after its subscribers finish. Transfer the event and the IDs of failed or deferred subscribers to `events.failed_events` atomically with removing it from the outbox.
- Broadcast shutdown to the consumer and the bus. Wait for the consumer's final handoff, seal admission and wait for accepted work. Defer retries that have not started.
- On startup, transfer eligible failed rows into the outbox before serving requests. Subscriber processing follows the regular delivery path.

## Consequences

The outbox stores the event until delivery or transfer is durable. Subscriber IDs are persisted and must stay stable across releases. A subscriber with effects outside the PostgreSQL transaction needs its own idempotency mechanism. Graceful shutdown waits for active subscribers to return.

## Plan

Apply the additive schema migration and stop all consumers using destructive reads before starting claim-based consumers. The startup pass handles legacy rows eligible for full replay. Stop writers and drain or reconcile tracked deliveries before running the down migration, which removes the subscriber progress fields. The database transition and verification cases are specified in the [implementation plan](../plans/event-delivery-shutdown-and-recovery.md).

## Verification

The PostgreSQL integration tests exercise reclaiming an expired delivery, rolling back a subscriber's changes when its claim expires, requeueing only the failed subscriber and transferring a legacy row with concurrent startups. The repository-wide lint check still reports unchecked publish errors in existing producers.
