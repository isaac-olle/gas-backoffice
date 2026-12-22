# 0019 — Require a management client for every new protected resource

Status: Superseded by ADR-026

## Context

A protected resource can be a service that needs to create a scope or register a consuming application through the backoffice API without a human session. Today the resource creation command takes no client ID. Clients belong to subscriptions, scopes belong to protected resources, and a scope's allowed clients identify its consumers. None of these relationships identifies the machine entitled to manage a resource. The protocol already supports the client credentials grant, while the backoffice routes authorize human users. [Creation service](../../internal/bounded_contexts/backoffice/protected_resources/application/create/service.go), [backoffice routes](../../internal/server/route_providers/backoffice.go) and [client credentials flow](../../internal/bounded_contexts/protocol/session/application/token/flows/client_credentials_grant.go).

## Decision

1. The creation endpoint requires the caller to supply the client ID. The HTTP 201 response omits that ID. The handler executes CreatePR, CreateClientForPR and CreateScopesForPRClient in that order through MultipleExecution. On failure, the transaction rolls back the rows and their outbox messages.
2. Store the association as backoffice.clients.managed_resource_id. The client owns the reference to the resource it manages. The resource uses the subscription from the path. The manager is created in the GAS resource's subscription with exactly client_credentials. Bootstrap injects a subscription resolver based on the configured GAS protected resource. Fresh seeds bind Gas User Manager using its authorization-code client.
3. The scope service receives the eight names from bootstrap. It locks the GAS protected resource, reuses active system definitions by resource and name, and inserts missing definitions. It grants the entire predefined set to the new machine manager. The request contract has no scope selection field.
4. The first bearer operation reads a scope of the bound resource. It checks the signed permission, the live client, the managed resource and the current GAS grant. Soft deletion or disabling makes the actor ineligible. A hard-deleted resource releases the foreign key association.

## Management scopes

Machine access depends on the token issuance, actor resolution and API enforcement policy in [ADR-020](0020-authorize-backoffice-api-operations-with-scoped-access-tokens.md).

The repository defines the following names in resource:action order. The seed provisions the management scopes on the Gas Backoffice protected resource and grants them to Gas User Manager alongside `openid`, `email` and `profile`. Each machine manager created by the protected resource endpoint receives the same management scope definitions. A similarly named scope created on a tenant resource must never satisfy this check. [Scope constants](../../internal/shared/domain/vo/scope_names.go) and [seed definition](../../scripts/seed.json).

| GAS Backoffice scope | Authority within the bound protected resource |
| --- | --- |
| `clients:create` | Register a consumer for this resource in the resource's subscription. |
| `clients:read` | Read or list consumers registered for this resource. |
| `clients:delete` | Soft-delete an exclusively owned consumer once exclusive ownership can be established. |
| `scopes:create` | Define a scope on this resource. |
| `scopes:read` | Read or list the resource's scopes. |
| `scopes:delete` | Soft-delete one of its scopes. |
| `scopes:add_allowed_client` | Grant a consumer access to a specific scope on this resource. |
| `scopes:remove_allowed_client` | Revoke that grant while preserving the consumer and its other grants. |

A workflow that creates a consumer and grants it a scope needs both permissions. The same check applies if grants are supplied in a creation payload. Derive the target subscription from the managed resource. Scope membership alone cannot establish exclusive ownership of a consumer. Keep machine deletion unavailable until there is an authoritative ownership rule covering shared consumers. Protect system resources and the GAS management scope catalog from tenant machine writes, including during bootstrap.

## Provisioning the catalog

The proposed source for the eight permission names is the existing [Go scope vocabulary](../../internal/shared/domain/vo/scope_names.go). Each name identifies an operation whose authorization check ships with GAS. The backoffice bootstrap selects those eight constants and passes them to the provisioning service constructor. Keeping that selection in the release means a new management operation can ship its permission and enforcement together. A YAML list would let installations select entries independently, but would introduce a second contract to validate against the implemented operations. Revisit deployment configuration if operators need different catalogs. Individual client grants already vary independently as persisted domain data.

The seed creates the Gas Backoffice resource, registers and binds the configured Gas User Manager client, grants the OIDC scopes, and executes the management scope provisioning command in the same transaction. An installation that already completed the seed requires a separate backfill for the new grants.

For the creation PUT, the handler dispatches CreatePR, CreateClientForPR and CreateScopesForPRClient in one unit of work. The last use case receives the eight GAS scope definitions through constructor injection, creates missing entries and grants them to the new manager within that transaction. Later registrations reuse the GAS definitions. The machine deletion route remains unavailable until consumer ownership is defined. See the [implementation plan](../plans/scoped-backoffice-management.md).

## Alternatives considered

- Keeping association optional avoids changing existing callers, but allows new resources to be provisioned without any identifiable machine manager.
- Always creating a dedicated client isolates credentials per resource, but forces operators to provision credentials even when an eligible machine identity already exists.
- Inferring management authority from scope membership reuses the existing allowed-client relation, but would let a consumer change the permissions governing its own access.

## Consequences

Provisioning callers, including seed flows, must select or create a client. The management binding alone cannot authenticate a machine. The operator also needs a provisioned client credential. Existing resources need an explicit assignment before they can use machine management. Inferring a manager from historical consumers would delegate authority without operator consent.

## Implementation inventory

The optional `client.client_secret` field registers a caller-supplied secret through the existing client secret creation command. When providing a secret, the caller also supplies its UUID as `client.client_secret_id`. The command uses the same transaction and GAS client authorization as the rest of the provisioning flow. GAS stores the secret hash. The HTTP 201 response includes only its identifier as `client_secret_id`. Callers may provide a secret, a public assertion key, or both.

The create request requires a `client` object with a `client_id` UUID. The `client_assertion_key` object is optional. The key object requires `public_key` and `client_assertion_key_id`. Each supplied ID identifies a new record and conflicts if already used. The public key accepts one RSA PKIX PEM block and uses RS256, matching the existing key endpoint. The handler appends the existing assertion-key creation command to the same transaction. Its security use case checks access to the GAS client. The successful response includes `client_assertion_key_id` when a key was registered. The private key stays with the caller.

| File | Types and responsibilities |
| --- | --- |
| internal/server/handlers/protected_resources/create_protected_resource.go | CreateProtectedResourceHandler and createProtectedResourceRequest validate the required client ID and assemble the provisioning commands. |
| internal/bounded_contexts/security/client_assertion_keys/application/create/command.go | NewDefaultCommand supplies the RS256 default for both HTTP entry points. |
| internal/server/handlers/security/create_client_assertion_key.go | CreateClientAssertionKeyHandler uses the same default command for standalone key registration. |
| internal/shared/domain/vo/public_key.go | PublicKey validates that a registered PEM contains a single PKIX public key block. |
| internal/bounded_contexts/security/client_assertion_keys/client_assertion_key.go | ClientAssertionKey uses the shared key factory to validate compatibility with the registered algorithm. |
| internal/bounded_contexts/security/client_assertion_keys/application/create/service_unit_test.go | Covers mismatched key algorithms and multiple PEM blocks at the assertion-key creation boundary. |
| internal/server/handlers/protected_resources/create_protected_resource_unit_test.go | Exercises the ordered command batch and the required request client ID. |
| internal/bounded_contexts/backoffice/clients/application/create_for_pr/{command,service}.go | New Command, CommandHandler and Service create a machine client through the existing creator, with GAS ownership and the new resource ID. |
| internal/bounded_contexts/backoffice/clients/application/create/command.go | Command carries the managed resource through client ownership. |
| internal/bounded_contexts/backoffice/clients/{ownership,client,primitives}.go | Ownership, Client restoration and ClientPrimitives round-trip the association. |
| internal/bounded_contexts/backoffice/clients/infrastructure/postgresql.go | PostgresClientRepository stores and restores the association and persists the system flag on insert. |
| internal/bounded_contexts/backoffice/scopes/application/create_scopes_for_pr_client/{command,service}.go | New Command, CommandHandler and Service provision the catalog and grant the predefined set. |
| internal/bounded_contexts/backoffice/scopes/infrastructure/postgresql.go | PostgresScopeRepository locks and resolves the GAS catalog. It also checks live machine access for ADR-020. |
| internal/server/handlers/seed/handler.go | The seed Handler binds Gas User Manager to the seeded resource and delegates the management scope grants to the provisioning use case. |
| scripts/seed.json | Registers the first administrator, the subscription, the Gas Backoffice and Gas Audit resources with their scopes, the Gas User Manager client (granted the three Backoffice OIDC scopes) and the identity providers. |
| cmd/api/bootstrap/modules/backoffice.go | RegisterBackoffice wires the catalog, GAS subscription resolver, commands and scope reader. |
| deploy/golang-migrate/20261222000002_backoffice.up.sql | Adds the nullable client reference, foreign key, active uniqueness and grant invariant. |

## Still open

Historical manager assignment, additional machine operations, consumer ownership and credential handoff beyond the existing GAS administrative API require follow-up. The create endpoint provisions a fresh manager. Existing-client selection requires a separate binding contract.

## Follow-up: superseded in part (ADR-024)

Backoffice now accepts GAS-subscription clients by ownership; see [ADR-024](0024-authenticate-each-bounded-context-with-its-own-audience.md).

## Follow-up: `managed_resource_id` removed

The association column `backoffice.clients.managed_resource_id`, its foreign key, its grant constraint and the
`WithManagedResource` command option no longer exist. The client created for a new protected resource is a normal
client of the GAS subscription with `client_credentials`; the management scopes are granted with the ordinary
`AddAllowedClient` on scopes the seed already created, with no catalog lock. `LockCatalog` and `CanReadAsManager`
were removed. A concurrent grant on the same scope fails with the usual optimistic-concurrency conflict.
