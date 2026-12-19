---
name: aggregate-root
description: Create or change a Go aggregate, its constructors, invariants, mutations and recorded events.
---

# Aggregate roots

Use the owning module under `internal/bounded_contexts/<bc>/<module>/`. The [client aggregate](../../../internal/bounded_contexts/backoffice/clients/client.go) illustrates private fields, typed IDs and the embedded aggregate root.

- Use `NewXxx` for creation. Validate the inputs, collect validation errors, establish ownership and initial state, and record the creation event on success.
- Use `FromPrimitives` for restoration. Rebuild typed values and initialize the root with an empty event list. Repositories and HTTP handlers use `ToPrimitives()` at their respective boundaries.
- Express decisions as behavior or typed `EnsureXxx` checks. Expose a typed ID when the caller needs it to wire an operation. Delegate subscription policy through the [tenancy boundary](../tenancy-boundary/SKILL.md).
- Record the domain event when a business mutation takes effect. A reaction that maintains a cached relation updates the projection without emitting a new event. Preserve immutable ownership.
- Leave events on the aggregate. The [use case](../create-use-case/SKILL.md) persists it and publishes its accumulated events in one call after a successful write.
