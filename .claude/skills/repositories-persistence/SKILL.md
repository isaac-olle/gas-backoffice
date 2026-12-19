---
name: repositories-persistence
description: Create, review, or change aggregate repositories, persistence ports, database adapters, optimistic concurrency, or repository-backed list queries in gas-backoffice.
---

# Repositories and persistence

Use this skill when changing a repository contract, its infrastructure implementation, or the persistence behavior behind an application service. Follow the project distinction between module-owned ports that speak in domain language and shared persistence abstractions that speak in generic or library terms.

## Port boundaries

- A module owns its repository port in that aggregate's `contracts.go`. It describes what the module needs in its own language, such as `Save(ctx, client)` or a module-specific lookup. Application and domain code depend on this port, never on a database adapter.
- Aggregate repositories implement the shared generic contract in [`internal/shared/persistance/repository.go`](../../../internal/shared/persistance/repository.go): `Save`, `Insert`, `SearchById`, `Matching`, `SoftDelete`, and `HardDelete`, with the aggregate and typed ID supplied as type parameters. The module port should embed this contract. Treat it as the complete default repository API.
- Add a module-specific repository method only when a concrete use case has a strong, explicit need that the generic contract cannot express cleanly. Prefer `Matching(criteria)` for ordinary filters. A specialized method is justified for a distinct lookup or atomic persistence operation whose semantics are part of the module contract, or when the generic form would require inefficient loading or leak infrastructure details into application code. State the consuming use case and why the generic methods are insufficient in the port comment or the change description.
- Do not add convenience aliases for `SearchById`/`Matching`, speculative methods for possible future callers, or SQL-shaped methods that expose tables, columns, or driver concepts. Keep the number of methods minimal; each additional method increases every adapter and mock's contract burden. Keep compile-time interface assertions in the adapter where useful.
- Shared secondary ports and persistence infrastructure describe technical capabilities and library interaction. Keep them independent of bounded-context vocabulary and aggregate rules. A PostgreSQL, Valkey, or other adapter translates between the shared/library contract and the module-owned port; it does not become a dependency of application or domain code.
- Keep specialized ports for projections, totals, logs, or other non-aggregate storage explicit and purpose-specific. Do not pretend a read model is an aggregate repository when it does not have aggregate CRUD semantics.
- Never call another module's infrastructure repository directly. Cross-module data belongs behind the owning module's port, a projection port, or the agreed event/bus boundary.

## Generic aggregate repository behavior

Preserve the semantics defined by [`repository.go`](../../../internal/shared/persistance/repository.go) and [`errors.go`](../../../internal/shared/persistance/errors.go):

- `Insert` is creation for a new ID. It is atomic, and an existing ID maps to `persistance.ErrAlreadyExists`, including an ID held by a soft-deleted row. Do not publish creation events unless insertion succeeds.
- `Save` persists a previously loaded aggregate. It must not silently become an upsert or recreate a missing/deleted row.
- `SearchById` and `Matching` restore domain objects from persisted primitives. Map absent active rows to the repository's established nil/not-found convention and exclude soft-deleted rows in ordinary lookups.
- `SoftDelete` affects only an active row and maps zero affected rows to `persistance.ErrAlreadyDeleted`. `HardDelete` is physical deletion and should be used only where the use case explicitly requires it.
- Return driver errors as infrastructure errors, with useful operation context. Translate storage outcomes to the shared persistence sentinels where the contract defines one; application services map those sentinels to application errors.
- Keep SQL parameterized. Criteria field names must go through the shared criteria translator/allowlist; page cursors and limits must use the existing persistence pagination helpers.

## Optimistic concurrency

Optimistic concurrency protects a load → change → save cycle from overwriting a newer write. Use it where competing writers can modify the same stored state; do not add it mechanically to inserts or append-only operations.

- The OCC version is persistence metadata, not domain behavior. Keep `occ_version` out of value objects, domain decisions, events, and public API primitives. Read and compare it in infrastructure SQL, increment it atomically on a successful update, and detect a stale write from the affected-row result.
- Some existing aggregates currently expose a `Version` through their primitives and adapters. Treat that as an existing implementation detail, not a pattern to copy into new repositories. Do not mix a broad removal/migration into an unrelated repository change; make such a refactor explicit and preserve compatibility deliberately.
- Translate a stale write to `persistance.ErrConcurrentModification`. Do not leak driver-specific row-count details or SQL into the service. Keep any metadata needed to carry the expected version within the persistence boundary; do not make a domain method responsible for version arithmetic.
- A normal request use case may map `ErrConcurrentModification` to an application `ConflictError`. This is an intentional outcome when the caller's command was based on stale state.
- An internal use case or event handler may retry an OCC conflict only when repeating the operation is semantically safe. A retry must reload current state and rerun authorization and all relevant invariants before applying the behavior again. Never retry by saving the same stale aggregate again.
- Event delivery retries and local OCC retries solve different problems. Event delivery retries a failed subscriber invocation under the event system's policy. A local use-case retry handles a known concurrency race within one invocation. Avoid unbounded or nested retry loops; choose a small bounded policy, document which layer owns it, and let non-retryable or exhausted conflicts propagate through the established error path.
- Do not assume every command is idempotent. Before adding retries, check emitted events, external side effects, generated IDs/secrets, and whether a previous attempt could have committed. For transactional writes, retry only after the transaction has rolled back and the operation can start from freshly loaded state.

## Transaction participation

- Repositories use the context-aware shared PostgreSQL adapter so statements join the ambient unit of work when one exists. Do not start a private transaction inside an ordinary repository method; the use-case command bus/unit of work owns transaction boundaries.
- Preserve the atomic relationship between aggregate writes and outbox inserts. A command transaction must commit both or neither.
- If a repository method genuinely needs a multi-statement atomic operation, use the existing unit-of-work/transaction boundary or document why a lower-level transaction is required. Do not hide commits from the caller.

## Implement or change a repository

1. Read the module's `contracts.go`, the shared persistence contract and errors, a neighboring adapter for the same storage, and the use cases that call the port.
2. Identify exactly which data and capabilities the module needs. Keep domain-facing method names and types in the module port; keep SQL/library details in infrastructure. Challenge every proposed method beyond the shared contract: name its real caller and explain why `Matching(criteria)` or another generic operation is inadequate.
3. Implement all shared aggregate repository methods with their documented semantics. Rebuild through `FromPrimitives`; do not construct domain aggregates by bypassing their restoration path.
4. For writes, handle atomic insert, ownership/parent constraints, soft deletion, and OCC in SQL where applicable. Make the affected-row interpretation explicit.
5. For reads, apply active-row filters, criteria, ordering, and optional keyset pagination consistently. Ensure authorization filters are applied to both list rows and any total.
6. Wrap raw driver errors with operation context, preserve shared sentinels with `%w`, and let the application service decide the public error type.
7. Check composition-root wiring, mocks, migrations/indexes, and focused repository integration tests whenever the port or persistence semantics change.

## Verification

For aggregate repositories, verify at least the affected contract paths: insert success and duplicate ID; load of present, absent, and soft-deleted rows; save success and stale-write conflict; soft-delete behavior; criteria and pagination where supported; and participation in an ambient transaction. Use PostgreSQL integration tests for SQL, constraints, transactions, and OCC behavior. Unit tests with mocks do not prove database semantics.

When a change adds retry behavior, verify that each retry reloads state, rechecks permission and invariants, has a finite bound, and cannot repeat an external side effect. Document whether the conflict is returned to the caller or retried internally and why.

## TODO: design decisions to settle

These are open decisions, not rules. Do not silently choose a project-wide policy while implementing an unrelated repository change:

- **OCC retry policy:** Decide when a use case returns a conflict immediately and when it may reload, reauthorize, recheck invariants, and retry. Define how this differs for HTTP-triggered use cases and event handlers, and how to avoid nested or duplicate retry loops.
- **OCC metadata boundary:** Decide how repositories retain and compare the expected persistence version without exposing `occ_version` through domain objects or public primitives. Existing aggregates currently expose `Version` in some primitives; removing that requires an explicit compatibility/refactoring decision.
- **Shared repository contract scope:** Confirm whether `persistance.Repository[T, I]` is required for every module repository or only aggregate repositories, and how specialized query, projection, log, and totals ports should be named and structured.
