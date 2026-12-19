# Event delivery shutdown and startup recovery

Status — proposed implementation plan.

## 1. Coordinate shutdown in bootstrap

In `cmd/api/bootstrap/bootstrap.go`, own a broadcast `stopping chan struct{}`, a `consumerDone chan struct{}` and a buffered `deliveryResult chan error` with capacity one. Inject the stop signal into the outbox consumer and the in-memory bus. Inject the result channel into the bus through `SubscriptionManager.Build`. The goroutine running the outbox consumer closes `consumerDone` when `Run` returns. Close the stop signal once when process shutdown starts. Route both SIGINT and SIGTERM through the server lifecycle in `internal/server/server.go`.

The signal stops new outbox claims and stops bus retries immediately. Wait for `consumerDone` before sealing bus admission. The consumer is the sole publisher to this bus in production during normal operation. A claim already underway may finish its handoff or be released. Then seal admission and wait for `deliveryResult` before closing PostgreSQL. HTTP requests finishing during shutdown can still commit new outbox rows for a later instance.

## 2. Claim outbox rows and acknowledge completed deliveries

In `internal/shared/buses/event/application/outbox/consumer.go`, make `Run` and `Poll` check the stop signal before each claim, including between events in a batch. Finish the current claim and handoff with a database timeout independent of the graceful stop signal. If the bus refuses the handoff, release the claim. If release fails, expiry makes the row available again. The consumer exits after this final action even when accepted deliveries are still running in the bus.

Replace the destructive `PopNext` contract in `event/contracts.go` and `infrastructure/persistance/outbox_repository.go` with a claim that returns the original event, a unique claim token and its expiry. Add nullable `claim_token UUID` and `claim_until TIMESTAMPTZ` columns with a constraint requiring both to be present or both absent. Add a nullable `target_subscriber_ids TEXT[]` and a `completed_subscriber_ids TEXT[] NOT NULL DEFAULT '{}'` to pin the target set once and record committed subscriber results. Existing outbox rows start available and get their target set on first delivery. Select an available or expired row in insertion order with `FOR UPDATE SKIP LOCKED`, update the token and expiry in the same statement and keep using the event primary key for updates. Use the existing insertion-order index initially and verify the claim query with representative backlog data.

Add a delivery-specific entry point to the in-memory bus for a claimed event. Its completion callback acknowledges that event in PostgreSQL and runs before the bus decrements `pendingDeliveries`. A successful acknowledgement deletes the outbox row. A terminal or shutdown-deferred failure is transferred to `failed_events` and the outbox row is deleted in the same transaction. Compare the claim token and expiry on renewal, progress writes, release and acknowledgement so an expired owner cannot update a reclaimed row. Renew leases while accepted events are queued or running. If renewal or acknowledgement fails, leave the durable row recoverable when its lease expires and report the error. Preserve undecodable rows by transferring the raw payload and decode failure to `failed_events` in the same way, with automatic recovery disabled until corrected.

For PostgreSQL subscribers, each successful handler attempt and its completion checkpoint must commit in the same transaction. Verify that every registered PostgreSQL handler joins that transaction through the existing unit of work and repository context. A subscriber with effects outside that transaction needs its own idempotency mechanism. Skip completed subscribers on reclaim. If the lease has expired or changed, roll back the handler transaction when its guarded checkpoint fails. A process crash after a claim or before final acknowledgement leaves a recoverable outbox row. An expired event may be claimed again, with only incomplete subscribers invoked.

## 3. Count pending deliveries and skip retries on shutdown

In `internal/shared/buses/event/infrastructure/in_memory.go`, keep one mutex-protected `pendingDeliveries` counter, plus the admission state. Increment once per admitted event before scheduling it. Add a proposed `CloseAdmission()` method for bootstrap to call after the consumer exits. Once sealed, `Publish` returns a closed-bus error.

- Finish first attempts for accepted events, including first attempts queued in the worker pool. Let every attempt already executing finish and keep its result. The application adds no deadline to the event bus drain. A slow subscriber delays readiness until its current attempt returns.
- Replace retry sleeps with a timer that can be interrupted by `stopping`. Check the signal again at the worker boundary before starting a queued retry. When stopping suppresses a retry, return a failure with the subscriber ID, the last handler error and the shutdown reason.
- Persist skipped retries and exhausted attempts through `FailedEventsRepository`. For claimed events, complete that write and remove the outbox row atomically. Decrement the counter after every subscriber has finished and the acknowledgement has returned. Send the result once when admission is sealed and the counter reaches zero. An already-idle bus reports immediately when sealed.
- Send a non-nil result if an acknowledgement or a required failure write could not be persisted. Bootstrap reports shutdown failure and the outstanding claim can be recovered.

For example, if the audit subscriber succeeded and a totals subscriber is waiting to retry, shutdown interrupts the retry delay. Persist the totals subscriber as pending and signal readiness after PostgreSQL acknowledges the write.

## 4. Persist the subscribers that need recovery

Add a stable subscriber ID to registration through `event/base_subscriber.go` and `cmd/api/bootstrap/modules/subscription_manager.go`. Use explicit IDs in the registration sites in `backoffice.go`, `backoffice_logs.go` and `security.go`. IDs identify the handler across deployments and are unique within the event types it handles. Treat renames as persisted-data changes.

Extend `internal/shared/buses/event/contracts.go` and `infrastructure/persistance/failed_events_repository.go`. Add a nullable `pending_subscriber_ids TEXT[]` column to `events.failed_events` and keep `event_id` as the primary key. Store the complete event primitives, author metadata, cause and pending IDs. Use the existing builder registry to restore the event with its original ID and author. Treat unknown subscriber IDs or unreadable payloads as recoverable operational failures and keep the affected records visible.

Deploy the additive schema migrations first. Stop the consumers still using destructive `PopNext` before the new claim-based consumers start, so an old consumer cannot delete an active claim. New failure rows always record the pending subscriber IDs.

Migrate existing failed rows during the startup transfer, based on the stated assumption that they can be replayed in full. For a legacy NULL entry, resolve its target subscriber IDs from the registered handlers for its event type, including wildcard handlers. Leave corrupt payloads or unknown event types visible for review. The transfer records the resolved target IDs on the outbox row and removes the failed row in one transaction. Each successfully transferred legacy row is therefore migrated once. Preserve any subscriber IDs already recorded on newer failures.

## 5. Requeue failed deliveries at startup

Add a requeue operation in `internal/shared/buses/event/infrastructure/persistance/` and wire it in bootstrap before starting this instance's HTTP server and regular outbox consumer. Run one bounded-batch pass over the eligible failures present at the start of the pass. Wait only for the database transfers to complete. Subscriber execution happens later in the regular delivery flow. If shutdown starts during startup, finish or roll back the current transfer and skip starting the service.

Lock failed rows with `FOR UPDATE SKIP LOCKED` so concurrent starters can safely transfer different batches. Insert each event into the outbox with its original ID, payload, occurrence time and author, and set `target_subscriber_ids` to the failed row's `pending_subscriber_ids`. Delete the failed row only after the insert succeeds, in the same PostgreSQL transaction. If an outbox row with that ID already exists, preserve the failed row and report the conflict. The normal consumer owns delivery, acknowledgements and retry limits for requeued events. If they fail again, they return to `failed_events`.

Use the existing failed-at index and capture a PostgreSQL timestamp as the pass cutoff. Page by `(failed_at, event_id)` to cover the startup set without selecting failures created again during that pass, including failures generated by other active instances. Preserve the regular outbox claim order.

## 6. Verify behavior and record the architecture decision

- **Outbox consumer** — stop with an empty queue, between claims and during a claim. Verify the last handoff or release completes before `consumerDone`, and later rows remain.
- **PostgreSQL outbox claims** — simulate process exit after claiming and after one subscriber commits. Verify an expired row can be reclaimed, the checkpointed subscriber is skipped and a stale token cannot acknowledge it. Roll back a transfer to `failed_events` and verify the outbox row remains claimable. Verify a malformed payload is retained for investigation.
- **In-memory bus** — stop while idle, while a first attempt is queued, while a handler is executing, during a retry delay and while a retry is queued. Verify that admission closes, retries are skipped where applicable, the correct subscriber IDs reach PostgreSQL and a single result arrives after the last persistence operation. Cover a failed persistence write.
- **Startup requeue with PostgreSQL** — requeue an event where totals already succeeded and an audit subscriber was pending. Verify that startup completes with subscriber execution blocked, only the audit subscriber runs through the normal consumer, original event and author metadata survive, and a repeated failure survives for the next startup. Verify that two concurrent starters cannot transfer the same row, a failed transfer leaves the failed row intact, and the one-time legacy step leaves malformed rows and new rows with recorded subscribers intact.
- **Process lifecycle** — send SIGTERM and verify that the consumer stops, the bus reports completion and PostgreSQL stays open until then. Run the event packages with the race detector in an environment that supports it, followed by project lint, unit tests and PostgreSQL integration tests.
- Record the change to automatic recovery in a new ADR when implementing it. The original delivery behavior and lack of replay are documented in [ADR-006](../adr/0006-keep-outbox-as-an-outgoing-buffer.md).
