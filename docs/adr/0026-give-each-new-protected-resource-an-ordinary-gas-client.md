# 0026 — Give each new protected resource an ordinary client of the GAS subscription

Status: Accepted

## Context
ADR-019 proposed that every new protected resource gets a management client bound to it through
`backoffice.clients.managed_resource_id`. ADR-020 proposed authorizing machine access to Backoffice through that
binding plus a scope. Neither matches the code: authentication is now per bounded context (ADR-024), Backoffice
accepts the clients of the GAS subscription and each route enforces one scope with `ScopeMiddleware`, and the
binding column has no reader. Keeping the two ADRs as `Proposed` describes a design nobody will build.
Observed facts: the bound-resource checks (`CanReadAsManager`) had no caller, and `LockCatalog` existed only to
serialize writes of the shared management scopes made by the provisioning step.

## Decision
1. Creating a protected resource still creates a client for it (`create_client_for_pr`), but it is an ordinary
   client of the GAS subscription with `client_credentials`, named after the resource. There is no
   `managed_resource_id`. Why: the only property Backoffice needs from it is that it belongs to the GAS
   subscription, which is how Backoffice already admits machine clients; a second binding would add a rule with no
   reader.
2. The subscription comes from `GAS_SUBSCRIPTION_ID`, the value the seed uses to create it, and is injected into the
   service at bootstrap. Why: it is configuration known at startup; a database lookup per request added a query and
   a failure mode for a constant.
3. The client receives the management scopes through the ordinary grant (`AddAllowedClient`) on scopes the seed
   created. The step fails with `GAS_SCOPE_MISSING` if one is absent and takes no catalog lock. Why: it is the same
   operation any client gets, so it follows the same concurrency rule (optimistic version, `409` on collision).
4. Machine access is authorized by the three layers already in place: the token's audience and typ (ADR-024), the
   client's subscription and the scope required by the route. The "bound to the target PR" check of ADR-019/020 is
   dropped. Why: a client of the GAS subscription with the scope may act on resources of the subscription it is
   allowed to reach; narrowing it to one PR was not implemented and is not required now.

## Alternatives considered
- Keep `managed_resource_id` and derive the management scopes from it: no writes to shared scopes, but it adds a
  special case to scope resolution in protocol for a marker nothing else uses. Rejected.
- Keep the catalog lock: avoids the `409` on simultaneous PR creations, but serializes every creation on one row to
  protect a grant that behaves like any other. Rejected; the conflict is accepted and the caller retries.
- Leave ADR-019/020 as `Proposed`: misleading, since the code diverges from them.

## Consequences
- Two PRs created at the same moment can make one request fail with `409`; retrying succeeds. There is no automatic
  retry.
- A client created for a PR is not distinguishable from another GAS client except by its name. Nothing prevents it
  from acting on other resources of the subscription that its scopes allow.
- The seed must create the management scopes before any PR is created through the API.
- ADR-019 and ADR-020 are `Superseded by ADR-026`; their text is kept as history.

## Verification
`go build`, `go vet` (also `-tags integration`), `go test ./...`, the `_event_handlers` packages and
`golangci-lint` pass. The SQL changes (migrations, inserts, unique indexes) were not run against PostgreSQL and the
provisioning step was not exercised end to end.

## Still open
- Whether a client should be limited to the resource it was created for.
- A retry for the `409` when the management scopes are granted concurrently.
