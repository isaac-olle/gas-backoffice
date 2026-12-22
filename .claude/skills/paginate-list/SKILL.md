---
name: paginate-list
description: Add or review cursor pagination and projected totals for Go collection endpoints in gas-backoffice. Use when changing list contracts, keyset queries, authorization filters, or the totals projection.
---

# Paginate a list

## Design intent

Backoffice collections can grow enough that a `COUNT(*)` on every list request becomes expensive. The list API therefore returns one page at a time, and `pagination.total` comes from a maintained projection in `backoffice.totals` instead of counting the full source collection on every request.

This design moves work from reads to writes: list requests avoid repeated full counts, while lifecycle event handlers and log-writing paths maintain the totals projection. Preserve that tradeoff when changing a list. A direct count may be appropriate only when the collection is deliberately small or has another explicit design reason; do not casually replace a projected total with a per-request count.

## HTTP and page queries

- The six collection GETs live under `/v1/<bc>` (backoffice, user_manager, audit): `clients`, `protected-resources`, `users`, `subscriptions`, `events`, and `errors`. They accept `limit` from 1 to 100 (default 50) and an optional `cursor`. The response contains `items` and `pagination` with `limit`, `next_cursor`, `has_more`, and `total`. Empty pages return `items: []`; terminal pages have a null `next_cursor`.
- Follow the route, handler, query bus, list service, and repository. Reuse `ParseListPage`, `MakeListPage`, and the typed `criteria.PageRequest` and `criteria.Page` at their existing boundaries. Keep pagination optional in `Criteria`, so internal searches such as cascades can still fetch every matching row. Keep existing item primitives. [HTTP helpers](../../../internal/server/handlers/helpers/list_page.go)
- Use keyset pagination: the cursor contains the last returned row's sort key and unique ID. Keep sort order, cursor predicate, null placement, and tie breaker aligned. Read `limit + 1` matching rows, return at most `limit`, and use the extra row for `has_more`. Parameterize cursor values in SQL.
- Cursors are opaque and versioned, and are scoped to the endpoint and caller authorization context. Preserve the existing scope inputs when changing cursor behavior. Parse and validate every request independently; a cursor never replaces authorization checks. Malformed or incompatible parameters return HTTP 400.
- Apply identical visibility rules to page rows and total. Soft-deleted resources are excluded. No authorized subscriptions means an empty page and total zero.
- Names sort by `name ASC, id ASC`. Event and error logs sort by `occurred_at DESC NULLS LAST, event_id/error_id DESC`; an empty timestamp cursor continues within the null segment. See [SQL helpers](../../../internal/shared/persistance/infrastructure/list_page.go).

## Totals projection

`backoffice.totals` stores counters keyed by `(table_name, group_type, group_id)`. `group_type` identifies the kind of grouping (for example `global`, `subscription`, or `author`); `group_id` is empty for a global total and otherwise identifies the group. The shared `TotalsRepository` reads a single counter or sums counters for a set of authorized groups. Missing group counters mean zero; a missing global counter is a projection error. A migration backfills totals from existing rows before the projection is used.

| Collection | Total source |
|---|---|
| `clients` | Global counter for system administrators; sum of counters for authorized subscriptions otherwise |
| `protected-resources` | Global counter for system administrators; sum of counters for authorized subscriptions otherwise |
| `users` | Counter grouped by the list's `author_id` |
| `subscriptions` | Global counter for system administrators; live count of active rows matching authorized subscription IDs otherwise |
| `events` | Global `audit_events` counter |
| `errors` | Global `errors` counter |

The list total describes the visible collection and can briefly lag list rows while asynchronous event deliveries are pending. Keep the same authorization scope for list and total. Do not expose a global projection to a restricted caller.

## Event and counter guarantees

The totals design assumes one committed effect per event and subscriber. Delivery and recovery own that contract. A repeated or missed effect causes drift, as can a retry after only one of several counter updates commits. Lifecycle handlers increment on creation and decrement on deletion; log totals are maintained through their event or write path. Trust this delivery contract when maintaining the projection. Do not add a per-event deduplication table, membership reconciliation, or replay compensation just for totals unless the event delivery guarantee or architecture is explicitly changed.

Lifecycle counters are eventually consistent and use signed deltas. Apply a decrement even at zero. If the group has no counter row yet, create it at `-1` so a later increment can bring it back to zero. A missing global counter still signals a projection error. Preserve temporary negative values when storing and reading totals so an earlier decrement is reflected until the matching increment arrives. Keep the global and group adjustments for one delivery in the same unit of work.

Keep the update path paired with the source lifecycle and make failures visible through the existing event and error handling. Follow [ADR-014](../../../docs/adr/0014-project-totals-for-backoffice-lists.md) and [ADR-015](../../../docs/adr/0015-increment-log-totals-after-commit.md). The audit handler increments only when it inserts a row, in the same transaction. Error totals increment after the log insert commits. Physical deletion decrements log totals through PostgreSQL triggers.

## Verification

- Check repeated sort keys, tenant filters, invalid and cross-scope cursors, empty pages, terminal pages, and that page rows and totals use the same visibility rules.
- For a totals change, verify migration backfill, counter keys and grouping, create/delete adjustments, soft-delete behavior, and the relevant failure handling. Verify that a decrement before its increment converges to the same total as the reverse order. Duplicated or missing deliveries can still cause drift.
- Verify indexes support the keyset page query. Run PostgreSQL integration tests when changing persistence or migrations. Update affected consumers and Postman examples when the HTTP contract changes.
