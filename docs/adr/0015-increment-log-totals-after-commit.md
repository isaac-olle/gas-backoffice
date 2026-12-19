# 0015 — Increment log totals in application handlers

Status: Accepted

## Context

Audit events and errors each have a global counter in `backoffice.totals`. Concurrent inserts can compete for the same counter row. Updating the counter while the source transaction is open holds that row lock until the source transaction commits.

## Decision

- `RecordAuditEvent` and `IncrementAuditTotals` subscribe to all events independently. The counter adds one per delivery and relies on the event delivery layer to avoid duplicate deliveries. Subscriber writes commit independently.
- The error manager dispatches through a dedicated command bus without an enclosing transaction. The error log create service increments after PostgreSQL confirms that the insert added a row. PostgreSQL still decrements counters for physical SQL deletes.
- Each log defines a `Repository` with `Save` and `List` and uses the shared `TotalsRepository`. The shared PostgreSQL store increments each global counter through an atomic `UPDATE`.

## Recovery and rollout

A crash or failed database write between the error insert and the counter update can leave an error outside its counter. Failures in the second step are reported through the application logger. To repair drift, pause log writes and wait for pending increments to finish before invoking `Recount` or performing the equivalent SQL recount. Direct SQL inserts are covered by the same recovery procedure.

Deploy the application together with the migration that moves increments out of the insert triggers. Pause log writers during the cutover so each write follows the matching counting path. The rollback recounts the log tables before restoring the insert triggers.

## Batching remains a design option

The two `Increment` methods are candidates for batching if measurements show contention or write overhead. Before adopting batching, design how pending increments survive a process restart, how retries avoid double counting, and how reconciliation separates pending changes from the rows it has already counted. Use measured write rates and acceptable total freshness to choose the flush policy.

## Follow-up — Share the command registry

Bootstrap uses one in-memory command registry. Business commands run through the transactional decorator, and the error manager dispatches directly to the shared registry with its own context. The error log insert commits before the best-effort counter update, so a failed counter update can leave the log available for investigation.

## Follow-up — Count audit rows in the recording handler

`RecordAuditEvent` now saves the audit row and increments its total in one unit of
work. The handler increments only when the insert adds a row. A repeated event
therefore leaves the total unchanged, and an increment failure rolls back the
insert so the delivery can retry both writes. The separate
`increment-audit-total` subscriber is retired. Repair any existing audit drift
from the stored rows with a recount, including failures from the retired subscriber.
