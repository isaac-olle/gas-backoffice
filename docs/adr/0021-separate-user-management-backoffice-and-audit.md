# 0021 — Separate user management, resource administration, and audit

Status: Proposed

## Context

The backoffice packages and route provider combined login, user administration, OAuth resource configuration, and audit. The work on access policies made the different boundaries visible. A user session belongs to user management. A client manages resources using a protocol token on routes enabled for that actor. Audit consumes records from every context and exposes administrative reads.

## Decision

- **User manager** owns users, subscriptions, membership, and user sessions. Its auth module issues and verifies the user session token. Its identity provider adapter reads the login configuration from the backoffice schema through its existing projection.
- **Backoffice** owns protected resources, clients, scopes, and identity providers. Its route provider declares the credential policy for each protected operation and uses the user-manager session verifier for browser calls. The protocol bounded context issues client-credentials tokens. Opening a machine operation still requires an explicit route and resource authorization per ADR-020.
- **Audit** owns event and error logs. Its route provider restricts reads to system administrators authenticated by user manager. Its event subscriber and error adapter continue to receive data from other contexts.
- Keep the public `/v1/backoffice` routes, existing JWT profiles and configuration, and established roles and subscriptions. Keep the existing persisted event types, builder registrations, and subscriber IDs so pending and failed deliveries remain readable.

Each context has its own Go packages, bootstrap registration, HTTP route provider and PostgreSQL schema. The three providers share the public base path for client compatibility. The deployed binary and database remain shared.

The HTTP authentication package wires separate UserManager and Backoffice authenticators to the shared JWT middleware. Audit composes the UserManager cookie middleware with its administrator role check. The seed provisions the Gas Backoffice protected resource and Gas User Manager authorization-code client under GAS and grants that client the three OIDC scopes and the management catalog defined in ADR-019.

## Communication between contexts

Each bounded context exposes an HTTP API as its integration boundary, including when two contexts run in the same process or on the same host. A caller uses the target context's public request and response contract and authenticates as an API client. Localhost is a deployment address only and does not grant trust.

Context application services and repositories are not called directly across context boundaries. The composition root can still wire shared runtime infrastructure, such as the event bus and outbox, because these carry integration events rather than direct calls into another context's application layer. Events handle asynchronous reactions. HTTP handles request and response interactions that need an immediate result.

The API host may bind each context to an internal listener and expose it through a local HTTP client. Keep these endpoints separate from the public route providers and apply the same authentication and authorization contracts. When contexts are deployed independently, configure the same client against the remote service URL. Do not rely on an HTTP round trip as part of a database transaction spanning contexts. Cross-context writes need an explicit workflow with retry and failure handling.

The first rollout should move an existing cross-context call behind an HTTP client only when its API contract and authentication are defined. Existing projections and event delivery can remain until each consumer has an HTTP endpoint that returns the data or behavior it needs. Splitting routes alone does not establish an HTTP integration contract.

## Database migration

Move users, subscriptions, subscription members, and sessions from `backoffice` to `user_manager`. Move `events.audit_events` and `public.errors` to `audit`. Keep the existing table names within their new schemas. PostgreSQL moves the existing tables with their data, indexes, foreign keys, and table grants. The migration grants schema usage to the application role.

Keep cross-schema subscription foreign keys and the identity provider projection in the same database. The shared totals projection stays in `backoffice.totals` under its existing keys. The timestamp trigger function, protocol, security, seed, and outbox storage keep their existing locations.

Deployment applies migrations before it replaces API instances. The migration creates writable, security-invoker views under the former names so the previous API and new API can address the same rows during rollout. The new repositories use the owning schemas. Drop the compatibility views in a later migration once consumers of the old names have been retired. The down migration removes the views and moves the original tables back. Roll back the application before applying the down migration.

## Alternatives considered

Moving packages alone would clarify Go responsibilities while leaving database names at odds with ownership. Moving to independent services and databases would require distributed coordination for subscription checks, cascades, and deployment. The schema split keeps existing transaction boundaries and referential integrity.

## Verification

The route registration test checks the existing public paths across all three providers. A disposable PostgreSQL instance verified that the migration preserves existing rows and the resource-to-subscription foreign key. The application role could read and write through both the previous and current names. The down migration restored access through the original names. Focused integration tests passed for authentication storage, subscriptions, audit, and the subscription deletion cascade through the outbox.
