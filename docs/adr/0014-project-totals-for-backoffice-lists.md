# 0014 — Project totals for backoffice lists

Status: Accepted

## Context

Backoffice tables need to display the number of visible records and fetch one page at a time. Counting the complete result set for each page makes the cost of a small page depend on the size of the collection. Client and protected resource counts also depend on the caller's subscriptions.

## Decision

- Store global and grouped counts in PostgreSQL. Increment and decrement clients, protected resources, users, and subscriptions by one when their lifecycle event is delivered.
- Maintain audit and error totals with row triggers in the source transaction. A duplicate insert that PostgreSQL ignores contributes zero. The same triggers decrement totals when log rows are deleted.
- Apply the caller's visibility rules when reading both the page and its total. Restricted subscription lists count the active rows matching their authorized IDs directly. Other list totals read the projection. Page queries fetch one extra row to establish whether a next page exists.

## HTTP contract

The collection GETs for `clients`, `protected-resources`, `users`, `subscriptions`, `events`, and `errors` under `/v1/backoffice` return:

```json
{
  "items": [],
  "pagination": {
    "limit": 50,
    "next_cursor": null,
    "has_more": false,
    "total": 0
  }
}
```

`limit` defaults to 50 and accepts 1–100. Send `pagination.next_cursor` as `cursor` on the following request with the same authorization scope. Invalid parameters return HTTP 400. `pagination.total` covers the entire visible collection and can lag behind the current rows when outbox delivery is pending.

## Operations

Apply the totals and list-index migrations before rolling out the API and restart outbox consumers with the new subscribers. Quiesce writers and consumers during cutover so a lifecycle event is not applied twice around the baseline. The migration locks the six source tables while it captures the baseline.

If a total drifts, check failed deliveries and compare the affected counter with a source count using the same visibility predicate. A general resynchronization process remains to be designed.

The global audit and error rows serialize concurrent counter updates within each log.

## Verification

The Go unit suite and PostgreSQL integration tests passed. A migration cycle with existing data matched the source counts for all six lists, including scoped counts and soft-deleted fixtures. With 20,000 synthetic clients, PostgreSQL used the new index to retrieve the first administrator page. The filtered query used the existing subscription index.

## Follow-up — Use group names for counter keys

The totals migration follow-up renames the keys to `group_type` and `group_id` so they are distinct from the authorization scopes managed in Backoffice. A group can represent the complete collection, a subscription, or a creator. The migration preserves all counts and memberships.

Apply the rename with the matching API and outbox worker version during cutover. When reusing the original backfill inserts for a rebuild, use `group_type` and `group_id` in place of the old column names.

## Follow-up — Reconcile membership on replay

The outbox worker serializes reconciliation per aggregate and compares the stored membership with the current source row in the same transaction. Replays produce no counter change when those states already match, so the migration drops the separate processed-event table. A schema rollback recreates it empty. The rolled-back worker can rebuild its entries during normal processing while reconciliation continues to protect the totals.

## Follow-up — Audit and error counter keys

The migration seeds each log counter with a `COUNT(*)` of the retained source rows. Both counters live in `backoffice.totals`, where `group_type = 'global'` and `group_id = ''`.

| Source table | PostgreSQL trigger | Counter key in `backoffice.totals.table_name` |
|---|---|---|
| `events.audit_events` | `update_audit_total` | `audit_events` |
| `public.errors` | `update_error_total` | `errors` |

Both triggers call `backoffice.adjust_log_total()` after each inserted or deleted row. The function increments or decrements the counter in the source transaction, so the row change and the counter change commit or roll back together. Inserts skipped by `ON CONFLICT DO NOTHING` leave the counter unchanged.

The API reads the stored counters for `pagination.total`. To verify either counter, compare its `total` with `COUNT(*)` on its source table in the same PostgreSQL statement.

[ADR-015](0015-increment-log-totals-after-commit.md) changes how the audit and error counters are written.

## Follow-up — Direct event increments

The lifecycle subscribers for clients, protected resources, users, and subscriptions now increment or decrement the affected counter by one. They do not reconcile a member against the source row. Migration `20261213000006` removes `totals_members`; the initial backfill in migration `20261213000001` still seeds the counters. User events do not carry the creator ID, so their totals repository reads `users.author_id` before adjusting the author's counter. Repeated lifecycle deliveries would adjust the counter repeatedly. The design for a later full recount is separate from event delivery.

## Follow-up — Allow decrements before increments

Lifecycle handlers can process a deletion before its creation. Apply both signed
deltas regardless of their order. A decrement can temporarily make a total negative
or create a missing group counter at `-1`. The later increment compensates it.
Global counters must still be seeded. Migration `20261219000002` removes the check
that prevented storing negative totals.
