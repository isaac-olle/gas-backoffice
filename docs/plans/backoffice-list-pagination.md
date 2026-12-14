# Backoffice list pagination and totals

Status: Superseded by [ADR-014](../adr/0014-project-totals-for-backoffice-lists.md).

## 1. Define the HTTP contract

Apply pagination to the six collection GETs under `/v1/backoffice`. Preserve the item fields and the visibility rules of each list. Coordinate the switch from arrays to page objects with the frontend deploy.

- Accept `limit` from 1 to 100, defaulting to 50, and an optional `cursor`. Reject malformed parameters with the API's normal 400 response.
- Return `items`, `pagination.limit`, `pagination.next_cursor`, `pagination.has_more`, and `pagination.total`. Use an empty array for an empty page and a null next cursor at the end.
- Fetch up to `limit + 1` matching rows. Trim the extra row, set `has_more` from its presence, and build the next cursor from the last returned row when there is another page. The total is independent of the cursor and can lag behind the rows.
- Use versioned opaque cursors scoped to an endpoint and its filter values. Reapply current authorization on every request. Use a fixed order with a unique tie breaker and match the cursor comparison to that order. The frontend keeps the cursors for pages it has visited to support Previous. A cursor can resume only from a known position. Inserts, deletes, and changes to a sort key can affect later pages.

## 2. Add the totals read model and migration

Create `backoffice.totals` with `table_name TEXT`, `scope_type TEXT`, `scope_id TEXT`, and `total BIGINT`, all required. Use `(table_name, scope_type, scope_id)` as the primary key. Use fixed keys in code and an empty scope ID for global rows.

Each module owns the meaning of its counters and the contracts that read and update them. Share the physical table and atomic SQL implementation in backoffice infrastructure. Wire the module adapters in the composition root. The totals are read projections derived from the source records.

Declare a separate `clients.TotalsRepository` in `internal/bounded_contexts/backoffice/clients/contracts.go`. It exposes `Increment` and `Decrement` for one event and one subscription, plus reads for the global total and the sum over authorized subscriptions. Keep the aggregate persistence contract `clients.Repository` focused on clients. Add the module adapter in `clients/infrastructure/postgres_totals_repository.go`, backed by the common SQL implementation. Inject the totals repository into the client totals handlers and the client `list` service in `cmd/api/bootstrap/modules/backoffice.go`. Apply the same separation when other modules add projected totals. For logs, the source writer and the totals adapter participate in the same transaction.

| List | Counter rows | How the endpoint gets its total | Page order |
|---|---|---|---|
| `/clients` | `clients/global` and `clients/subscription/<id>` | Read the global row or sum the authorized subscription rows. | `name ASC, id ASC` |
| `/protected-resources` | `protected_resources/global` and `protected_resources/subscription/<id>` | Read the global row or sum the authorized subscription rows. | `name ASC, id ASC` |
| `/users` | `users/author/<id>` | Read the row for the administrator used by the existing `author_id` filter. | `name ASC, id ASC` |
| `/subscriptions` | `subscriptions/global` | Read the global row for administrators. For a restricted caller, count the active subscriptions matching the authorized IDs in PostgreSQL. | `name ASC, id ASC` |
| `/events` | `audit_events/global` | Read the global counter for retained rows in `events.audit_events`. | `occurred_at DESC, event_id DESC` |
| `/errors` | `errors/global` | Read the global counter for retained rows in `public.errors`. | `occurred_at DESC NULLS LAST, error_id DESC` |

Use the same visibility predicate for the page and the total. Count only active rows where the list filters on `deleted_at IS NULL`. An empty set of authorized subscriptions returns an empty page and total zero. After backfill, a missing scoped counter means zero. Make missing global rows visible as a projection failure so an incomplete backfill does not appear to be a valid empty collection.

## 3. Maintain the counters from persisted changes

Place each handler under `internal/bounded_contexts/backoffice/<module>/application/_event_handlers/` and register it in `cmd/api/bootstrap/modules/backoffice.go`.

| Module | Creation handler | Deletion handler |
|---|---|---|
| `clients` | `increment_client_totals_on_client_created.go` | `decrement_client_totals_on_client_deleted.go` |
| `protected_resources` | `increment_protected_resource_totals_on_protected_resource_created.go` | `decrement_protected_resource_totals_on_protected_resource_deleted.go` |
| `users` | `increment_user_total_on_user_created.go` | `decrement_user_total_on_user_deleted.go` |
| `subscriptions` | `increment_subscription_total_on_subscription_created.go` | `decrement_subscription_total_on_subscription_deleted.go` |

Handlers call the module's `Increment` or `Decrement` port once per event. The call carries the event ID and the scope the module needs, such as a subscription ID or the original creator's ID. The adapter applies every affected counter in that call using atomic SQL arithmetic. A client or protected resource event updates the global and subscription counters together.

1. Use the existing typed outbox events for client, protected resource, user, and subscription lifecycle changes. Map inserts that create a visible row to +1 and transitions out of the visible set to -1. Inspect hard delete, cascades, and seed paths before wiring the consumers. A hard delete of an already soft-deleted row contributes zero. Cascade handlers update child totals through the child events.
2. Verify that user events can identify the persisted `author_id`. Include it in the event and builder where needed, using the original creator even when someone else performs the delete. Plan compatibility for queued events without the new field before rollout.
3. Create `backoffice.totals_processed_events` with `event_id UUID PRIMARY KEY`. Record the event ID and apply its counter changes in the same transaction. Touch multiple keys in a consistent order. Replaying a handled event contributes zero. Check how the consumer handles failures and out of order delivery. A delta requires a known starting point and that the paired transitions can be applied safely. If delivery order cannot be guaranteed, use a per-resource projection with an authoritative state and a version to calculate the delta. Surface integrity failures and provide a way to repair or replay them.
4. Update the event and error totals atomically with the audit and error row writes. The audit subscriber already consumes events. Increment only when the source insert actually adds a row, including when a duplicate ID is ignored. The error log writer is the source for errors, which avoids generating an audit event just to count an error. If a retention path deletes rows, decrement from the rows it actually removes.

## 4. Wire the list queries

Keep each existing `application/list` use case and its `List` service method. The handlers maintain the projections through the repository ports as part of event processing.

1. Implement clients and protected resources first. Add opt-in cursor pagination to `Criteria` only where the existing APIs use it. Keep the existing unbounded `Matching` behavior for cascades and other internal callers. Use typed page results across the query bus and module-owned read contracts.
2. Add users and subscriptions next. Reuse the HTTP request and response shape. Preserve the specialized subscription query and its membership filtering.
3. Add events and errors. Extend their dedicated read methods and preserve their latest-first sort. If error timestamps are nullable, handle the null segment explicitly in both the SQL cursor predicate and the cursor representation.
4. Inspect the filtered and administrator query plans with representative data. Existing indexes that start with `subscription_id` can help a scoped query, but a global order across subscriptions may need a different index. Add indexes in separate migrations where the query plans justify them.
5. Update the API contract, existing Postman requests, and frontend consumers. Reset cursor history on filter changes. Use `has_more` for Next and the projected total for display.

## 5. Backfill, verify, and roll out

- In a controlled cutover, pause relevant writers and drain the existing outbox to a known boundary. Pause consumers before the backfill. Populate global counters even for empty tables, and group active rows by subscription or creator. Validate against fresh source counts before enabling the new consumers, then resume processing and writes. This boundary prevents a backlog event from applying a delta already included in the baseline. If the deployment needs continuous writes, design and test a compatible snapshot and replay boundary first.
- Compare projection totals with source counts as an operational reconciliation check. Provide a rebuild procedure using the same boundary. Monitor outbox lag and failed deliveries so a stale total is diagnosable.
- Test repeated names and timestamps, page boundaries, empty and invalid cursors, authorization isolation, and an intentionally stale total. Verify creation, soft delete, cascade, event replay, concurrent updates, duplicate log inserts, and backfill against PostgreSQL. Confirm the normal page queries for projected lists read counters instead of counting the base table.
- Record the project decision through the repository's ADR workflow when the design is accepted. Deploy the paginated JSON contract after the backfill, projection checks, and frontend changes are ready.
