# Project rules for coding agents

These rules describe one architecture and how this repository applies it. The reference implementation
is the Go project `gas-backoffice` (`~/GolandProjects/gas-backoffice`); this repository (Iqana, Python, in
`v2/`) follows the same ideas where it needed them. Each rule says how it shows up here:

- **Iqana:** how this repository applies the rule.
- **Not used in Iqana:** the rule belongs to the architecture but this project never needed it. Keep it in
  mind; apply it if the need appears, and record that in an ADR.

`docs/architecture-blueprint.md` has the complete templates (Go) to build a project like `gas-backoffice`
from scratch: every file of an aggregate, a use case, an event, the buses, the outbox, an endpoint and its
tests. Read it before creating a new aggregate, module or project.

## Scope

- `v1/` is the earlier implementation. Current development is in `v2/`. Preserve V1 unless the task
  explicitly concerns it.
- Keep changes focused on the request. Before adding an agent, use case, aggregate or shared abstraction,
  identify the responsibility it owns in the existing flow.
- Code, comments, docs and ADRs are written in English. Talk to the user in their language.

## 1. Folder structure

A bounded context (BC) groups modules; a module is exactly one aggregate. Every module has the same layout.

```text
internal/                                   (Go)
├── bounded_contexts/<bc>/<aggregate>/
│   ├── <aggregate>.go          aggregate root: struct, New, FromPrimitives, behavior
│   ├── primitives.go           XxxPrimitives + ToPrimitives (+ OwnershipPrimitives)
│   ├── ownership.go            Ownership VO (who owns the aggregate)
│   ├── contracts.go            Repository and other ports of the module
│   ├── error_messages.go       ErrorCode constants of the module
│   ├── <name>_projection.go    read-only projections of other aggregates the module needs
│   ├── vos/                    one file per value object
│   ├── domain_services/        Finders, checkers, other domain services
│   ├── application/
│   │   ├── _event_handlers/    one file per handler
│   │   └── <action>/           one directory per use case: command.go|query.go + service.go
│   ├── infrastructure/         postgresql.go, projection repositories, other adapters
│   └── mocks/                  generated from contracts.go (mockery)
├── server/                     HTTP by context: <bc>/{handlers,middleware,route_provider.go}, shared/ (ADR-023)
└── shared/                     app_errors, buses, domain (aggregate, vo, ids, criteria),
                                domain_services, events/<bc>/, persistance, logger
cmd/api/bootstrap/              composition root: modules/<bc>.go wires repos, services, handlers
```

**Iqana:**

```text
v2/iqana/
├── modules/<module>/           report, step, text (one aggregate each)
│   ├── domain/                 aggregate, VOs, typed results, projections, contracts.py
│   ├── domain_services/        e.g. step/domain_services/analyze_csv_file.py
│   ├── application/<action>/   __init__.py, command.py|query.py, service.py
│   ├── application/event_handlers.py
│   └── infrastructure/         Mongo repositories, agent adapters, CSV, metrics
├── shared/
│   ├── domain/contracts.py     contracts shared infrastructure implements
│   ├── events/                 every event, extending Event
│   ├── infrastructure/         gateway, Critic, event bus
│   ├── ports/                  data types the shared contracts exchange
│   └── errors.py
├── bootstrap.py                composition root
└── api.py                      HTTP routes (FastAPI)
v2/tests/{unit,integration}/, v2/tests/support.py
```

- A use-case directory holds only `__init__.py`, `service.py` and the applicable `command.py` or
  `query.py`. Any other file needs to be discussed and justified. `__init__.py` exports the public types
  with `__all__`.
- **Iqana** names use-case directories as agent nouns (`registrar/`, `opener/`, `recorder/`,
  `contextualizer/`); Go names them as verbs (`create/`, `get/`, `list/`, `soft_delete/`,
  `add_allowed_client/`). Both name the action; follow the convention of the project you are in.
- Contracts of a module are together in one file (`contracts.go`, `domain/contracts.py`).
- The domain never imports the application layer.

## 2. Aggregates

- One aggregate root per module. Fields are private. The aggregate embeds the shared root
  (`*aggregate.Root`) that records domain events.
- **Two constructors.** `NewXxx(rawParams..., ownership)` is real creation: it validates raw input,
  accumulates every error (`app_errors.NewEmptyErrorArray()`), builds the VOs, sets the initial lifecycle
  state (`version: 1`, `enabled: true`) and records a `XxxCreated` event. `FromPrimitives(p)` rebuilds from
  storage: it re-parses everything and **never records events**. Callers never build the struct directly.
- Every mutation is a behavior method that changes state and records one event (`AddAllowedClient`,
  `Disable`, `Delete`). Validation methods are named `EnsureXxx` and return a typed error.
- **Iqana:** factories are `Report.open`, `Step.create`, step results' `new_succeeded`/`new_failed`;
  restoration is `Report.restore` / the repository's `model_validate`. Iqana aggregates do not record
  domain events: `RegisterStep` publishes a step through the `StepPublisher` contract.

### Parent and child aggregates

- The child holds the parent's id in its ownership, fixed at creation and immutable
  (`Scope.ownership.ProtectedResourceId`). **The child is the only source of truth for the relation.**
- The parent may keep a projection of its children's ids (`*vo.SetVo[ids.ScopeId]`) only when it saves a
  real cost (a `JOIN` or an extra endpoint on a frequent read). That projection is a read cache: it is
  changed only by event handlers reacting to the child's events (`ScopeCreated` → add, `ScopeDeleted` →
  remove), never by a command, and those reaction methods record no event.
- Never duplicate a relation on both sides without that benefit; query it live with
  `Repository.Matching(criteria)` instead.
- A reaction that changes another aggregate goes through the normal cycle: **Finder → behavior method →
  `Repository.Save()`** with the optimistic version check. Never a raw `UPDATE`/`array_append` that skips
  `Save`.
- Cascading soft deletes are handled by each child's module. Record the child's deletion event and persist
  the soft delete before publishing. See [ADR-004](docs/adr/0004-cascade-soft-deletes-with-domain-events.md).
- **Iqana:** `Report` is the parent of the steps of the `step` module. `Report.steps` (the `Steps` VO) is
  that projection, fed only by step events through `RecordStep`; the `steps` collection is the source of
  truth. `FileAnalysis` is a VO inside the FileAnalyzer step, not a child aggregate.

## 3. Value objects and ids

- One file per VO in `vos/`. The constructor validates and returns an error; an invalid VO cannot exist.
  `String()` is the main accessor. Domain-level `validate_*` functions are a smell: move the rule into the
  constructor of the VO or aggregate that must hold it.
- Ids are typed structs over a UUID (`type ScopeId struct{ Uuid }`), never aliases, with `NewXxxId()` and
  `NewXxxIdFromString(raw) (XxxId, error)`. They live together in `shared/domain/vo/ids/`.
- Collections of ids are `*vo.SetVo[ids.XxxId]` (generic set). Ownership is a VO (`Ownership`) with
  `NewOwnership(raw...)` and `NewOwnershipFromVos(typed...)`.
- **Iqana:** pydantic models (frozen where they are values), `Steps` is an immutable collection VO with
  `add` returning a new instance, ids are `UUID`. Typed id classes per aggregate **are not used in Iqana**.

## 4. Projections in the domain

- A projection is a small, read-only view of another aggregate that this module needs to decide something
  (`scopes.ClientProjection{ClientId, SubscriptionId}`). It lives next to the aggregate
  (`client_projection.go`), has its own port in `contracts.go` (`ClientProjectionRepository`), its own
  Finder, and an infrastructure repository that reads only the needed columns.
- Use a projection instead of loading the other aggregate or calling another module's service.
- **Iqana:** `report/domain/step_records.py` holds typed records of the step module's `Step` (common
  interface + the payload the report reads).

## 5. Tell, don't ask

- Callers tell the aggregate what to do; they do not read its state to decide for it.
  `scope.EnsureClientSubscription(clientSubscriptionId)`, not `if scope.SubscriptionId() == ...`.
- Authorization is the same. In user manager, `SubscriptionAuthorizer.Check(resource, author)` (it lives in
  user manager) calls `resource.EnsureSubscriptionAccess(author.SubscriptionIDs())`. Backoffice and security
  callers are machine clients of one subscription, so they only check ownership:
  `resource.EnsureSubscriptionAccess([]ids.SubscriptionId{cmd.owner})` ([ADR-024](docs/adr/0024-authenticate-each-bounded-context-with-its-own-audience.md)).
- Getters are an exception for ids needed to wire things, not a way to make decisions outside the
  aggregate. A `get` use case may return the aggregate to the infrastructure layer, which converts it with
  `ToPrimitives()`; nothing else reads its internals.

## 6. Use cases

- One directory per use case. `command.go`/`query.go` holds the type constant
  (`"command.<bc>.<aggregate>.<action>"`), the struct with private fields, `NewXxx`, `Type()`, the bus handler
  and `Handle()`, which only does `command.Process[*Command, context.Context](ctx, cmd, h.service.Xxx)`.
  `service.go` holds the logic. **Iqana:** commands are frozen dataclasses; there is no bus handler, the
  event handlers call `execute(command)`.
- **The order inside a service is always new → get → check → set → publish:**
  1. **new:** build the typed values from the command's raw input (`ids.NewScopeIdFromString`, VOs). A bad
     input is a `BadRequestError`.
  2. **get:** use a Finder when the use case requires a single aggregate to exist. Use the repository's
     `SearchById` directly when a missing row is an expected result. Load each aggregate **once** per request.
  3. **check:** authorization (user manager: `authorizer.Check(aggregate, cmd.author)`; backoffice and security:
     ownership via `cmd.owner`) and cross-aggregate invariants
     (`scope.EnsureClientSubscription(...)`, duplicate-name checkers).
  4. **set:** call the aggregate's behavior method (or `NewXxx` on create).
  5. **publish:** use `repository.Insert(ctx, aggregate)` for a new ID and
     `repository.Save(ctx, aggregate)` for changes to a loaded aggregate. Map `ErrAlreadyExists` and
     `ErrConcurrentModification` to a `ConflictError`, then publish domain events only after persistence succeeds.
- Services never construct their dependencies; everything comes through the constructor and is wired in the
  composition root.
- A service depends only on contracts owned by its module. It never calls another module's infrastructure
  or a shared port directly; cross-module communication goes through a projection, an event, or a
  command/query bus (only by explicit consensus).
- Protected user manager use cases receive the `Author` explicitly in the command/query; backoffice and
  security use cases receive the owning subscription (`owner`) instead and never an `Author`. The handler
  takes it from the authenticated context. The service does not read it from a hidden context value.
- Inject Finders (`domain_services/<aggregate>_finder.go`): they do `SearchById`, map a nil result to a
  typed `NotFoundError` and wrap infrastructure errors. Event handlers return Finder errors to the consumer,
  which records failed deliveries through `FailedEventsRepository`.

## 7. CQRS: commands, queries and execution

- **Configuration BCs (REST, CRUD-like; e.g. `backoffice`):** every write is a command through the command
  bus, every read a query through the query bus.
  - Handlers never touch the raw bus: they depend on `CommandExecutor` (`SingleExecution`,
    `MultipleExecution` for several commands in one unit of work).
  - Queries are dispatched with `query.DispatchTyped[T](ctx, bus, qry)`.
  - A `get` returns the aggregate; the HTTP handler converts it with `ToPrimitives()`.
- **Execution BCs (a protocol or a workflow; e.g. `protocol/session`, Iqana):** the buses add little. The
  services are called directly, often with strategies (§13). Commands and queries are still separate types,
  but the flow is a sequence of steps, not a set of independent writes.
- **Iqana is an execution BC:** report generation is a choreography of events (ADR-0025). `POST /reports`
  publishes `ReportRequested`; each step's handler runs its use case and registers a `Step`; the report
  module projects the step events. The read side is `ReportQueries`. **Command and query buses are not
  used in Iqana.**

## 8. Events

- Events are typed structs in `shared/events/<bc>/` (one folder per context that emits events: `backoffice`, `user_manager`, `protocol`, `security`), one file each, embedding `event.BaseEvent`, with a
  `Type` constant `"<bc>.<aggregate>.<past_verb>"` (`backoffice.scope.created`), a `NewXxx(...)` constructor
  and a `Data` map. Each has a builder registered in a `BuilderRegistry` to rebuild it from primitives.
- Aggregates record events in behavior methods; the service publishes them **after** saving.
- Event handlers live in `application/_event_handlers/`, one file per handler, named
  `<action>_on_<event>.go` (`remove_client_from_scopes_on_client_deleted.go`), with
  `Handle(ctx, TypedEvent) error`. They are registered in the composition root with
  `subsManager.AddInMemorySubscription(event.NewInMemorySubscriber[Event](h.Handle))`.
- **Iqana:** events extend `shared.events.Event` (frozen pydantic, required `event_type`); step events
  (`ContexterCompleted`, `FileAnalysisCompleted`, `MixerCompleted`, `ReporterCompleted`, `StepFailed`) carry
  the step's primitives. Each module's handlers are one class in `application/event_handlers.py`. A step
  that fails publishes `StepFailed`; no step handler listens to it, so the chain stops, and the report
  module records it and marks the report `failed` with the cause. Any error inside a step handler is
  recorded as a failed step. The bus is in memory (`InMemoryEventBus`).

## 9. Outbox

- **Not used in Iqana** (events are lost if the process stops; ADR-0025 records it).
- How it works in the reference: a `TransactionalCommandBus` wraps every command in a `UnitOfWork`. The
  event bus the services use is the outbox `EventBus`: `Publish` inserts the events into
  `events.outbox_event_bus` inside the same transaction as the aggregate write, so both commit or neither
  does. The outbox repository locks one pending row with `FOR UPDATE SKIP LOCKED` and passes the full
  message to the consumer. The consumer rebuilds the event with the `BuilderRegistry`, restores the author
  and runs subscribers within a savepoint. Successful subscriber writes and outbox removal commit together.
  On failure, the consumer rolls back subscriber writes and stores the original message and error through
  `FailedEventsRepository`. The failed record and outbox removal commit together. The consumer processes
  outgoing rows only. See [ADR-006](docs/adr/0006-keep-outbox-as-an-outgoing-buffer.md).
- Use it when an event must not be lost or published without its write.

## 10. Repositories

- A standard aggregate CRUD port lives in `contracts.go` and embeds the generic repository
  `persistance.Repository[*Scope, ids.ScopeId]` (`Save`, `Insert`, `SearchById`, `Matching(criteria)`,
  `SoftDelete`, `HardDelete`), plus specific finders (`FindByAllowedClientId`).
- Every implementation of the generic repository provides `Insert`. PostgreSQL performs creation
  atomically using the primary key and `INSERT ... ON CONFLICT (id) DO NOTHING`. Zero rows affected returns
  `persistance.ErrAlreadyExists`, including for soft-deleted IDs. Publish creation events only after an insert
  succeeds. See [ADR-001](docs/adr/0001-make-aggregate-creation-atomic.md).
- Aggregates with a real load → change → save cycle carry `version` and use optimistic concurrency. For
  clients, scopes and protected resources, `Save` updates the existing active row and checks its ownership
  and expected version in the same SQL statement. A successful write increments the version. Zero rows
  affected returns `persistance.ErrConcurrentModification`. The user repository checks the version on the
  update branch of its existing upsert. Add optimistic concurrency when a repository has competing
  read → modify → write operations. See [ADR-002](docs/adr/0002-guard-updates-with-optimistic-concurrency.md).
- Reads map rows to `XxxPrimitives` and call `FromPrimitives`. Every standard SQL search on a table with
  soft deletion filters `deleted_at IS NULL`. When a search needs to distinguish an absent row from a
  soft-deleted row, expose an explicit lookup that includes deleted rows and returns
  `deleted_at IS NOT NULL AS is_deleted`. Use a Finder for required rows. See [ADR-004](docs/adr/0004-cascade-soft-deletes-with-domain-events.md).
- `criteria.Criteria{Filters: ...}` expresses filters; `ToPostgresql` validates field names.
- The infrastructure returns raw errors (`fmt.Errorf`); the service wraps them.
- **Iqana:** MongoDB. `ReportRepository` (write side, `save`/`get`) and `ReportQueries` (read side the API
  uses) are separate contracts; `StepRepository`; `MongoMonitoringRepository`. Work on one report is
  serialized by a per-report lock in its event handlers instead of OCC. **Criteria, soft delete and OCC are
  not used in Iqana.**

## 11. Primitives only in infrastructure

- `ToPrimitives()` (Iqana: `to_primitives()`) is called only by infrastructure: repositories, HTTP handlers,
  publishers. The application and domain layers work with typed objects.
- JSON exposed over HTTP is `snake_case`; every exposed primitives struct has explicit `json` tags.
  Responses defined by an external spec (OAuth2 token, JWKS) are built by hand with the spec's names.

## 12. Errors

- Every module declares its codes in `error_messages.go`:
  `ErrScopeNotFound app_errors.ErrorCode = "SCOPE_NOT_FOUND"`.
- Domain and application return `app_errors.BadRequestError|NotFoundError|ConflictError|ForbiddenError|
  UnauthorizedError|InternalError(code).WithDescription(...).WithCause(err, public)`. Never return an
  `ErrorCode` as an `error`. Propagate with `app_errors.AddTrace(err)`.
- Constructors accumulate validation errors and return them together.
- Infrastructure returns raw errors; the service wraps them (`InternalError(ErrXxxNotSaved).WithCause(err,
  false)`). Causes are private unless marked public.
- The HTTP error middleware turns any error into an `AppError`, adds the request id, runs the error managers
  (log, persisted error log) and the presenter maps the type to the status code.
- **Iqana:** plain exceptions (`ValueError`, `LookupError`, `ConfigurationError` in `shared/errors.py`) and
  failed step results carry the cause. **Typed `AppError`s, error codes and presenters are not used in
  Iqana.**

## 13. HTTP, middlewares, chain of responsibility and strategies

### Endpoint paths

- **Create is a `PUT` with a client-generated id**, and the path carries the creation context:
  - `PUT /subscriptions/:subscription_id/protected-resources/:protected_resource_id`
  - `PUT /subscriptions/:subscription_id/protected-resources/:protected_resource_id/scopes/:scope_id`
  - `PUT /subscriptions/:subscription_id/clients/:client_id/secrets/:secret_id`
- **An existing resource is addressed by its own id only**, without its parents: `GET|DELETE
  /scopes/:scope_id`, `PATCH /protected-resources/:protected_resource_id/name`, `PATCH
  /scopes/:scope_id/enable|disable`.
- Operations on a relation are sub-resources of the resource that owns the relation:
  `POST|DELETE /scopes/:scope_id/allowed-clients/:client_id`.
- Lists are filtered by the caller: `GET /clients`, `GET /protected-resources`.
- When adding an authenticated Backoffice or Audit endpoint, follow [sync-endpoint-scopes](.claude/skills/sync-endpoint-scopes/SKILL.md) to seed the operation on its owning protected resource.
- Every endpoint is under `/v1/<bounded_context>/...` (`user_manager`, `backoffice`, `audit`, `oauth2`); the seed is `/v1/seed`. See [ADR-023](docs/adr/0023-organize-the-http-server-by-bounded-context.md).
- Status codes: create `201` without body, other commands `204`, reads `200` with the primitives.
- **Iqana:** `POST /reports` returns `202` with a server-generated id, `GET /reports/{id}`,
  `GET /reports`, `GET /reports/{id}/events|usage`. It does not follow the `PUT` rule; a new create
  endpoint should (`PUT /reports/{report_id}`).

### Handlers and middlewares

- One handler per action (`create_scope.go`) implementing `Execute(c) (any, error)`, `Success(c, result)
  error`, `Default(c)` (template method); `HandlerMiddleware.Run(h)` turns it into a route. Handlers read
  ids from the context through injected functions (`ids.ScopeIdFromContext`), never from the body.
- Path-param middlewares parse `:xxx_id` into the typed id and put it in the context (bad id → `400`).
- Order on a route group: request id, error middleware, authentication, role, subscription, path params,
  handler.
- The backoffice federated login service validates the browser cookie against the encrypted login state
  before exchanging the authorization code ([ADR-010](docs/adr/0010-bind-federated-login-to-the-browser.md)).
- Backoffice JWT verification checks the expected signed `typ` claim. Protected routes use
  `backoffice_access`; session refresh uses `backoffice_refresh`. See [ADR-007](docs/adr/0007-distinguish-backoffice-access-and-refresh-tokens.md).
- Backoffice refresh tokens carry a signed `jti`. Rotate the session's current ID atomically before
  sending replacement cookies. See [ADR-008](docs/adr/0008-rotate-backoffice-refresh-tokens-on-use.md).
- The backoffice `AccessTokenVerifier` verifies the JWT and maps `sid`, `jti`, `sub`, system role and
  membership claims into typed VOs in `AccessTokenClaims`. Keep this translation in infrastructure so
  application and domain services consume typed claims without reparsing them.
- A backoffice session has exactly one current access-token `jti` and one current refresh-token `jti`.
  Refresh replaces both; tokens issued before that refresh are invalid immediately.
- Backoffice sessions expire eight hours after login. Access tokens last up to one hour, and refresh
  tokens share the original session deadline. See [ADR-011](docs/adr/0011-limit-backoffice-session-lifetime.md).
- Use PostgreSQL for backoffice session storage. See
  [ADR-013](docs/adr/0013-store-backoffice-sessions-in-postgresql.md).
- Security verifies `private_key_jwt` against the configured token endpoint audience. The protocol
  adapter checks reuse of the verified `jti` within its process. See [ADR-009](docs/adr/0009-validate-and-consume-client-assertions.md).
- **Chain of responsibility:** the error middleware runs every `ErrorManager` in turn. The execution BC's client authentication tries each `Method` until one
  `CanProcess` the credentials.
- Each bounded context defines its authentication rules in its own `server/<bc>/middleware/authentication.go`, which delegates to the shared JWT authenticator; routes then enforce one scope each with `ScopeMiddleware` ([ADR-024](docs/adr/0024-authenticate-each-bounded-context-with-its-own-audience.md), [ADR-026](docs/adr/0026-give-each-new-protected-resource-an-ordinary-gas-client.md)).
- **Strategies:** subscription `Resolver`,
  `ErrorPresenter` (API, OAuth2, OpenID). **Iqana:** the metric strategies (`metric_strategies.py`) compute
  each measurement operation.
- **Middlewares, handler chains and authentication are not used in Iqana** (FastAPI routes in `api.py`).

## 14. Composition root

- Go backoffice HTTP routes keep their public prefix and have separate `user_manager`, `backoffice`, and
  `audit` providers and PostgreSQL schemas. User manager owns session authentication.
  See [ADR-021](docs/adr/0021-separate-user-management-backoffice-and-audit.md).

- Everything is wired in one place (`cmd/api/bootstrap/modules/<bc>.go`; Iqana: `v2/iqana/bootstrap.py`):
  repositories → Finders and domain services → services → bus handlers or event handlers → routes.
  Shared singletons are created once and injected.
- **Iqana:** the event workflow is built on the first request (`ensure_event_workflow`) so a missing API
  key is reported to that request; Critic flavours are loaded at startup, so a change to a Critic prompt
  needs a server restart.

## 15. Tests

For a specific linter diagnostic or test failure supplied by the user, use
[fix-reported-failure](.claude/skills/fix-reported-failure/SKILL.md). This workflow overrides the general
verification scope below. Run the full linter or test suite only when the user requests it.

Follow the `tests` skill (`.claude/skills/tests/`).

- **Unit tests cover the application:** services, event handlers and HTTP handlers, with fakes or generated
  mocks of the contracts. **There are no tests of domain classes:** the domain is tested through the
  service that uses it.
- **Integration tests cover infrastructure classes** against the real library or component, and remove
  every trace they leave (own database dropped by a cleanup registered first, temporary folders, closed
  clients).
- Go reference: external test package (`package xxx_test`), `t.Parallel()`, table-driven cases, an Object
  Mother per package (`mother_unit_test.go`, functional options `withXxx`), mockery mocks with
  `EXPECT()`, files `*_unit_test.go` / `*_integration_test.go`, `golangci-lint run` before `go test`.
- Iqana: `make test` from `v2/` (starts MongoDB), run each new test module alone too, `uvx ruff check
  --select F821,F401`.

## 16. Iqana specifics

- Keep numerical processing deterministic. Agents request measurements and interpret results; Python
  computes them and records source, window and temporal basis.
- Report generation (ADR-0025): `step` owns Contexter, FileAnalyzer, Mixer and Reporter. The
  `AnalyzeCsvFile` domain service runs Swapper → Insighter → Data Analyzer and its Asker loop; the Data
  Analyzer can inspect the complete catalog. There is no Planner.
- Every model call (agent or Critic) goes through the `ModelCallRunner`, so it is recorded in the monitoring.
  Modules provide their Critic flavour and acceptance threshold. Agent adapters and module-specific Critic
  flavours live in the infrastructure of their module; shared owns the reusable Critic, reviewed-step
  orchestration, common Critic instructions, the gateway port and adapter.
- Contracts that shared infrastructure implements (`AgentGateway`, `EventBus`, `Critic`,
  `CriticManagerPort`, `ModelCallRunner`, `Reviewer`) live in `shared/domain/contracts.py`;
  `shared/ports/` keeps only the data types they exchange. Keep `shared/` free of aggregate roots.
- Formats the domain does not interpret (an agent's JSON schema, scan chunks) live in the adapter that
  defines them and travel through the domain as primitives (ADR-0028).
- Reports interpret, not only describe (ADR-0027): metrics are explained from the dictionary; hypotheses
  about participants or causes are labelled, tied to named proxies, with contradicting evidence, what would
  confirm them and a confidence; external context only when labelled and without figures; no internal stage
  names in the report.
- Before moving a DTO into a module's domain, explain its domain responsibility and discuss it with the
  user. Pending: remove the `AgentCall` aggregate from the report domain when monitoring is redesigned.

## Changes and documentation

- Preserve inputs and outputs unless the request changes them. When a contract changes, update
  `v2/JSON_CONTRACTS.md` and the affected agent Markdown.
- Architectural decisions go in `v2/docs/adr/` through the `adr` skill (`.claude/skills/adr/`). An ADR
  marked `Proposed` is pending work, not a rule. Keep `v2/docs/ARCHITECTURE_EVOLUTION.md` concise.
- Run `make test` from `v2/` for backend changes. Frontend tests are outside the suite. Prove prompt and
  model behavior with a real run and say so; never claim a test proves it.
