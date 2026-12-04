# 0002 — Guard aggregate updates with optimistic concurrency

Status: Accepted

## Context

Clients, scopes, protected resources and users can be loaded and changed by independent requests or event handlers. Two writers can load the same version. Without a version check on the write, the second writer can silently discard the first writer's changes. The October 2026 decision in `CLAUDE.md` introduced optimistic concurrency using upserts. Separating creation from updates exposes another risk in that SQL shape. An update could take the insert branch if the row had been hard-deleted since it was loaded.

## Decision

1. For client, scope and protected resource updates, use a single `UPDATE` that checks the ID, ownership, active row status and expected version. Increment the version in the same statement. Zero rows affected returns `ErrConcurrentModification`. This preserves the first committed write and prevents stale saves from recreating deleted rows.
2. Keep the existing version check on user upserts. Apply optimistic concurrency where writers can load, change and save a shared aggregate. The credential issuance and deletion flows do not have that pattern.

## Alternatives considered

- Checking the version in application code before executing the write leaves a race between the check and the write.
- Retaining an upsert for client, scope and protected resource updates still permits insertion after a hard delete.
- Locking rows across the entire load and mutation cycle would hold database locks longer. A conditional update keeps the check and write atomic in one statement.

## Consequences

Concurrent writers cannot both update the same aggregate version. Client, scope and protected resource mutations treat deleted rows and ownership mismatches as failed writes using the same sentinel. The existing version columns are sufficient.

## Verification

`golangci-lint run ./...`, `go test ./...` and the explicitly selected client event handler tests passed. Repository integration tests compile with the integration build tag. Running the SQL assertions requires a migrated test database.

## Still open

User updates retain their versioned upsert. A hard deletion between load and save can still exercise its insert branch.
