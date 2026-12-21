# 0022 — Communicate between bounded contexts over HTTP

Status: Proposed

## Context

The application separates user manager, backoffice, protocol, security, and audit into bounded contexts. Their packages and route providers have distinct ownership, while the contexts still run in one deployed process and share a PostgreSQL database. Some runtime paths can call another context through a query bus or projection repository. That couples the caller to the callee's in-process wiring and makes a future deployment split require a new integration contract.

The team wants bounded contexts to communicate over HTTP, including when both endpoints resolve to localhost. Local deployment does not by itself define identity, authorization, failure behavior, or transactional guarantees.

## Decision

Every synchronous interaction between bounded contexts uses the receiving context's HTTP API contract. The caller uses an HTTP client and treats the receiving context as an independent service. The address may point to a local listener during a single-process deployment or to a remote service after deployment separation.

Each context owns its HTTP routes, request and response types, authentication policy, and authorization. Callers use a registered client identity with only the permissions needed by the receiving API. Localhost is a routing choice and does not bypass authentication or authorization.

Configuration contains an explicit base URL for every bounded context, including contexts in the same process. Internal clients resolve the receiving context's address from this configuration and build endpoint URLs from it. Loopback addresses are valid values. Do not infer a context URL from the API's public URL, a different context's URL, or a hard-coded default. Configuration validation reports a missing or invalid context URL during startup.

Use events through the existing outbox for asynchronous notifications and reactions. Use HTTP when the caller needs an immediate response. Do not expect a database transaction to span an HTTP call. A workflow that writes to multiple contexts must define retry, idempotency, and partial-failure handling.

An in-process caller must not invoke another context's application service or repository directly. It should use the same HTTP contract and client adapter as a remote caller. Shared composition-root infrastructure for transport, logging, and event delivery remains permitted.

## Deployment

The API host may expose a private listener for context APIs and bind it to loopback when all contexts run on one host. Public route providers remain the browser and external-client entry points. Internal clients use the configured URL for each receiving context and authenticated credentials. A deployment with separate processes changes the configured addresses without changing request contracts.

Internal endpoints must not be exposed publicly by default. Their route registration, authentication, and network binding are explicit configuration. The receiving context still performs authorization using the authenticated client and requested operation.

## Migration

Adopt HTTP per interaction. First identify the caller, owning context, required operation, data contract, authentication identity, and failure semantics. Add the receiving endpoint and client adapter, then move that interaction from a direct service or query-bus call. Keep projections or events that serve other consumers until those consumers have their own supported interaction.

Do not replace an in-process call with HTTP when the operation relies on an atomic write spanning contexts. Model that operation as an explicit workflow, or keep the transaction within the context that owns all changed data.

## Consequences

Contexts can move to separate processes without changing their integration contracts. The system gains network failure modes, request latency, and credential management even when services use localhost. Callers must handle timeouts and retry only idempotent requests. Cross-context data that is currently available through projections or shared schemas needs explicit read APIs before those dependencies can be removed.

This ADR sets the integration direction. It does not migrate existing calls or authorize every context to read or mutate another context's data. Each migration requires a defined API contract and authentication policy.
