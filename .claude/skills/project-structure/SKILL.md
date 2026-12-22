---
name: project-structure
description: Locate the owning bounded context, module and layer for new code in gas-backoffice.
---

# Place code by responsibility

Start with the business operation. Find a sibling in the same bounded context and trace its caller, module contract and bootstrap registration. Create the files the operation needs.

| Responsibility | Location and convention |
|---|---|
| Aggregate and invariants | `internal/bounded_contexts/<bc>/<module>/`. One aggregate per module. Keep its behavior in the aggregate file, restoration data in `primitives.go`, ports in `contracts.go`, and value objects in `vos/`. See [aggregate-root](../aggregate-root/SKILL.md). |
| Shared domain logic | Use the owning module's `domain_services/` for an operation shared by use cases. See [domain-services](../domain-services/SKILL.md). |
| Use case | Place the action in `application/<action>/service.go`. Bus-backed operations have a sibling `command.go` or `query.go`. Module event reactions live in `application/_event_handlers/`. See [create-use-case](../create-use-case/SKILL.md). |
| Persistence | Put module adapters in `infrastructure/`. Driver and transaction helpers live in `internal/shared/persistance/`. See [repositories-persistence](../repositories-persistence/SKILL.md). |
| HTTP | Place action handlers in `internal/server/<bc>/handlers/`, context middleware in `internal/server/<bc>/middleware/` (shared in `internal/server/shared/`), and route registration in the bounded context's provider. See [add-endpoint](../add-endpoint/SKILL.md) and [route-providers-by-context](../route-providers-by-context/SKILL.md). |
| Event definitions and wiring | Event types and builders live in `internal/shared/events/<bc>/`. Register builders and subscribers through `cmd/api/bootstrap/modules/`. See [core-coordination](../core-coordination/SKILL.md). |

Keep cross-module read projections and their ports with the module that consumes them. Put a policy in shared only when its responsibility spans modules, as with the [tenancy boundary](../tenancy-boundary/SKILL.md).
