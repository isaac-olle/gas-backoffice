# 0025 — Keep `subscription_id` in Backoffice and project subscription resources with events

Status: Accepted

## Context
A working-tree design stored resource ownership only in `user_manager.subscription_resources` (jsonb), exposed it to
Backoffice and Security through the `assigned_*` views and kept it in step with SQL triggers and a CTE in each
`Insert`. Backoffice rows had no `subscription_id`. Every read, `Save` and ownership check in `backoffice` and
`security` joined that projection, so those contexts depended on a `user_manager` table, and name uniqueness lived
in `CHECK` constraints on a jsonb column. The decision is to accept that Backoffice knows its subscription
(ADR-021 coupling) and to keep the user manager projection as a read model fed by events.

## Decision
1. `backoffice.clients`, `protected_resources` and `scopes` carry `subscription_id` again. Why: ownership checks,
   optimistic `Save` and reads touch one table, and the aggregates already carried the id in their ownership.
2. Active names are unique per subscription through partial unique indexes on `clients` and `protected_resources`
   (`scopes` keeps its per-resource index). `SubscriptionNameError` maps a `23505` on those indexes to
   `persistance.ErrDuplicateName`. Why: the check stays race-safe inside the write, without a projection.
3. `user_manager.subscription_resources` stays as a read model, maintained only by handlers in
   `user_manager/subscriptions/application/_event_handlers/`: client, protected resource and scope created, deleted
   and (protected resource) renamed. Why: user manager owns the subscription view of its resources and Backoffice
   does not call it.
4. `ScopeCreated`, `ScopeDeleted` and `ProtectedResourceNameUpdated` now carry `subscription_id`, as the client and
   protected resource events already did. Why: a handler cannot resolve the subscription from the Backoffice row
   after a deletion, and must not read Backoffice tables.
5. The projection port (`subscriptions.ResourceProjection`) uses idempotent jsonb set and remove statements, not
   Finder → mutate → Save. Why: it is a read model, not an aggregate; a replayed event leaves the same state and
   needs no version check. This is a conscious exception to the reaction rule in `AGENTS.md`, which targets
   aggregate mutations.

## Alternatives considered
- Keep ownership only in the projection and maintain it in SQL (the previous design): atomic and consistent, but
  Backoffice and Security depend on a `user_manager` table and trigger logic.
- Projection only, maintained by handlers, with Backoffice reading ownership from it: a new resource would have no
  owner until the outbox delivers the event, so reads, `Save` and uniqueness would be eventually consistent.
  Rejected.

## Consequences
- The `assigned_*` views, the `sync_*` triggers and the projection `CHECK` constraints are gone.
- The projection is eventually consistent and nothing reads it yet, apart from the trigger that blocks physically
  deleting a subscription that still owns resources. A failed handler is recorded in failed events.
- The old working-tree migrations were edited in place, as nothing is in production.

## Verification
`go build`, `go vet` (also `-tags integration`), `go test ./...`, the `_event_handlers` packages and
`golangci-lint` pass. The PostgreSQL integration tests and the new SQL (inserts, unique indexes, projection
statements) were not run against a database.

## Still open
- The SQL of the repositories and the projection is only compiled, not executed.
- No consumer reads `subscription_resources`; decide what should (listing, guards) before relying on it.
