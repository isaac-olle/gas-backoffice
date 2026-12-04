# 0001 — Make aggregate creation atomic

Status: Accepted

## Context

Clients, scopes and protected resources are created with an ID supplied by the caller. Their previous upserts used the primary key and version to decide whether to update an existing row. New aggregates start at version 1, so a creation request could replace mutable fields on an existing row that still had version 1. The upsert matched the ID and version without checking the existing row's ownership. A duplicate request could also publish a second creation event.

## Decision

1. Put `Insert` on the shared aggregate repository so every implementation offers the same creation guarantee. Use it in creation commands that depend on the shared contract. PostgreSQL attempts a single `INSERT ... ON CONFLICT (id) DO NOTHING` under the existing primary key. A conflict with an existing ID returns `ErrAlreadyExists`, including for a soft-deleted row.
2. Map that error to a command conflict and publish creation events only after persistence succeeds. The HTTP API presents a conflict as `409`.

## Alternatives considered

- A read before writing leaves a race between the absence check and the write.
- Adding ownership and version conditions to the old upsert still permits creation to change an existing row that meets those conditions.
- Declaring the method per module duplicates the contract and lets the meaning drift between repositories.

## Consequences

An ID can be created once while its row exists. A repeated request for that ID returns a conflict. The change uses existing primary keys and requires no schema migration.

## Verification

`golangci-lint run ./...` and `go test ./...` passed. The PostgreSQL repository integration tests compile with the integration build tag. Running them requires a migrated test database.
