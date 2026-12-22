---
name: sync-endpoint-scopes
description: Update the seed and environment scope IDs whenever an authenticated HTTP endpoint is added to Gas Backoffice or Gas Audit.
---

# Seed the authenticated endpoint's scope

Include the seed change in the same change as the endpoint. Check the owning route provider and its Gin group middleware. Authentication inherited from a group counts, including routes restricted to a user role.

Every authenticated Backoffice or Audit route enforces its scope in the route provider with
`middlewares.ScopeMiddleware(vo.ScopeXxx)`, after the BC's `Authentication.OnlyClients()`. The scope
constant lives in `internal/shared/domain/vo/scope_names.go`. A scope that is not enforced by a route, or an
enforced scope missing from the seed, makes the endpoint unusable or open, so the four places below must agree.

| Route prefix | Scope list in `scripts/seed.json` | Naming example | Environment key example |
| --- | --- | --- | --- |
| `/v1/backoffice` | `protected_resources.backoffice.scopes` | `clients:list` | `GAS_BACKOFFICE_CLIENTS_LIST_SCOPE_ID` |
| `/v1/audit` | `protected_resources.audit.scopes` | `read:events` | `GAS_AUDIT_READ_EVENTS_SCOPE_ID` |

0. Add the constant to `scope_names.go` and `middlewares.ScopeMiddleware(vo.ScopeXxx)` to the route in `internal/server/<bc>/route_provider.go`.
1. Add one distinct scope for the endpoint operation to its owning protected resource. For example, listing clients and reading one client have separate scopes. Set the entry's `id` to the environment placeholder and its `name` to the scope string.
2. Declare the new key in `.env.example` and assign a fresh UUID in each existing seed environment file, such as `.env.local` and `.env.dev`. Preserve existing IDs. The environment generator picks up `GAS_*_SCOPE_ID` keys from the template.
3. Keep the existing grant behavior. The seed grants every Backoffice scope to Gas User Manager. Audit scopes belong to the Audit resource.
4. Check that every `vo.Scope*` constant used by the Backoffice and Audit providers has a seed entry and an environment key.
5. Render the seed payload locally with fixture values. Check that the operation appears once under the intended resource, its placeholder resolves to a valid UUID, and that ID is unique across seeded scopes.
