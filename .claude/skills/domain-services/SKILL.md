---
name: domain-services
description: Design or review domain services in gas-backoffice, including finders, shared domain rules, repository-backed checks, and authorization policies.
---

# Domain services

Use this skill when deciding whether logic belongs in a domain service or when adding/changing a class under a module's `domain_services/` or `internal/shared/domain_services/`.

## The threshold for a domain service

A domain service is justified when **at least two use cases share absolutely the same domain logic**. Compare the full rule, not just similar-looking code: inputs, conditions, authorization scope, lookup behavior, ordering, error meaning, and state changes must be the same.

- Start by keeping one-use-case orchestration in that use case's `application/<action>/service.go`.
- Put an invariant about one aggregate's own state in that aggregate's behavior or `EnsureXxx` method, even if a use case currently calls it only once.
- Extract to a domain service only after confirming the same complete rule is needed by two or more use cases. Name the callers and the shared rule in the change description.
- Do not extract merely to shorten a service, share plumbing, create a generic helper, or anticipate future reuse. If the use cases differ in a meaningful condition or policy, keep their logic separate or factor only a truly identical smaller domain rule.

## Return the aggregate; never publish

**Every domain service method has the aggregate as its primary return value.** Return the same aggregate instance (possibly changed by domain behavior) together with an error, for example `(*scopes.Scope, error)`. A finder returns the aggregate it found. A rule/checker returns the supplied aggregate unchanged on success. On failure, follow the project's normal nil-result-plus-error convention, but never design a domain service API that returns only `error` or only a boolean/value.

This keeps the use case as the single owner of persistence and publication:

1. The application service obtains the aggregate and passes it through the shared domain operation.
2. The domain service applies the shared rule or aggregate behavior and returns the aggregate.
3. The application service persists the resulting aggregate.
4. The application service publishes that aggregate's accumulated domain events **once**, after persistence succeeds.

**A domain service never publishes the aggregate's domain events.** It must never call `eventBus.Publish`, pull or clear domain events, save aggregates, or dispatch commands. Only the application use case publishes, exactly once after its successful persistence. A domain service may change the aggregate through its behavior methods; those events stay on the returned aggregate for the use case to publish. Domain services do not construct dependencies; inject module-owned contracts through their constructor.

When a rule involves more than one aggregate, name the aggregate whose behavior/state is being evaluated as the return value. Other aggregates or projections are inputs/facts; do not mutate or publish them as side effects. If the operation cannot return an aggregate, it does not fit this project's domain-service convention: keep it in the appropriate query/policy boundary or domain object instead of adding a service that returns only a boolean, ID list, primitive, or error.

## Choose the right owner

- **Aggregate behavior / `EnsureXxx`:** a rule belongs to one aggregate's invariant or mutation. Tell the aggregate the facts it needs; do not inspect its state in the application service and decide on its behalf.
- **Domain service:** identical domain logic shared by multiple use cases, or a domain rule that needs a repository/domain contract and is shared by multiple use cases. The service returns the target aggregate.
- **Finder:** shared required-aggregate lookup. It returns the found aggregate; maps absence to the module's typed `NotFoundError`; wraps infrastructure failures as an application/domain `InternalError` with cause.
- **Application service:** request-specific sequencing, authorization inputs, transaction-aware persistence, mapping persistence sentinels, and the one publication after a successful write. Follow [create-use-case](../create-use-case/SKILL.md).
- **Infrastructure:** SQL, driver behavior, external libraries, serialization and adapters. A domain service may depend on the module's repository/projection port, never on a concrete adapter or SQL.

Keep the domain independent of the application layer. Domain services may use their owning module's contracts and domain types. Cross-module facts come through an explicit projection/port or the established shared policy contract; do not import another module's infrastructure.

## Implement a domain service

1. Find every use case that needs the rule. Confirm that their business conditions and outcomes are exactly the same. If there is only one caller, keep the logic in its application service or aggregate.
2. Identify the target aggregate and the exact domain decision. If it is a single-aggregate invariant, put it on that aggregate instead.
3. Define a narrow typed method that accepts the aggregate and any required typed facts, performs no persistence or publication, and returns the aggregate with an error.
4. Inject only the necessary module-owned contracts. Use a projection instead of loading another module's aggregate or depending on its adapter.
5. Return module-appropriate typed errors. Preserve an already classified `AppError`; callers extend its trace with `app_errors.AddTrace(err)`. Map raw repository failures at the boundary that has enough context to classify them.
6. Wire the service in the module composition root and inject it into each use case that shares the rule.
7. Keep the application use case responsible for saving and publishing exactly once after success. If the service changes the aggregate, publish the events accumulated on that returned aggregate.

## Existing code and migration

Some existing classes named domain services return only `error` or non-aggregate values (for example legacy checker/authorizer signatures). Treat those as existing conventions that may need review, not as permission to create more exceptions. Do not broaden an unrelated change into a bulk migration; when one is touched, preserve callers and make any contract migration explicit.

Relevant examples include [ScopeFinder](../../../internal/bounded_contexts/backoffice/scopes/domain_services/scope_finder.go), [DuplicateNameChecker](../../../internal/bounded_contexts/backoffice/scopes/domain_services/duplicate_name_checker.go), and the [shared subscription authorizer](../../../internal/shared/domain_services/subscription_authorizer.go). The latter also implements the cross-resource tenancy boundary described by [tenancy-boundary](../tenancy-boundary/SKILL.md); preserve that authorization responsibility when changing its return contract.

## Verification

Cover the shared rule through each caller or through the domain service plus focused use-case tests. Verify the aggregate returned is the one the use case persists, events remain on that aggregate, publication happens once after a successful write, and no publication occurs on rule or persistence failure. When extracting logic, include a case demonstrating that the previously separate callers receive the same decision and error semantics.
