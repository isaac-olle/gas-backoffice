# 0014 — Project totals for backoffice lists

Status: Accepted

## Context

Backoffice tables need to display the number of visible records and fetch one page at a time. Counting the complete result set for each page makes the cost of a small page depend on the size of the collection. Client and protected resource counts also depend on the caller's subscriptions.

## Decision

- Store global and scoped counts in PostgreSQL. Reconcile clients, protected resources, users, and subscriptions from their persisted state when the outbox delivers a lifecycle event. Keep one projected membership per active record. This lets backfill and replay overlap and lets old user events resolve the original creator from the source row or the projection.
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

Apply the totals and list-index migrations before rolling out the API and restart outbox consumers with the new subscribers. Quiesce legacy writers and consumers during cutover so a lifecycle event cannot be consumed by an old worker after the backfill. The migration locks the six source tables while it captures the baseline. The new workers can reconcile events left in the outbox from before the baseline.

If a total drifts, check failed deliveries and compare the affected counter with a source count using the same visibility predicate. To rebuild the projection, pause writers and consumers, then replace the membership and counter rows in one transaction using the two backfill inserts in the totals migration. Keep the processed-event records and resume the consumers after the rebuild commits.

The global audit and error rows serialize concurrent counter updates within each log. The outbox projection also stores one processed-event ID for each reconciled event.

## Verification

The Go unit suite and PostgreSQL integration tests passed. A migration cycle with existing data matched the source counts for all six lists, including scoped counts and soft-deleted fixtures. With 20,000 synthetic clients, PostgreSQL used the new index to retrieve the first administrator page. The filtered query used the existing subscription index.
