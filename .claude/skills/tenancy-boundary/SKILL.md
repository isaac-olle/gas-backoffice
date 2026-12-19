---
name: tenancy-boundary
description: Design, review, or change authorization at the boundary between authenticated people and tenant-owned API resources such as clients, protected resources, and scopes.
---

# Tenancy boundary

Use this skill whenever a change affects who can see or change a tenant-owned resource, how membership is represented, or where authorization is enforced. Treat tenancy as a domain boundary between a human principal and the API resources that person may access. In this project the boundary is a subscription. Other systems may call the same concept an account, organization, workspace, or tenant.

Before changing authorization, trace the whole path: authenticated claims become a typed `UserAuthor`; route middleware establishes system role and, where applicable, the requested subscription; the handler passes the author and typed resource IDs; an application service loads the resource and invokes the relevant authorization policy; the repository applies the resulting visibility filter. Compare a read and a write path, and inspect callers beyond HTTP such as query dispatch, event handling, and protocol flows. The policy must hold for every entry point.

## Separate the principal, boundary, and resource

- The **principal** is the authenticated person represented by `vo.UserAuthor`. Its user ID, global system role, and subscription memberships describe who is acting and which boundaries they can enter.
- The **tenancy boundary** is the subscription and its membership relation. Membership presence grants access to that subscription. A membership role can refine allowed actions within it. A global system administrator has cross-subscription access without needing explicit memberships.
- A **resource** is a client, protected resource, scope, or another aggregate owned by a subscription. Its own domain behavior decides whether the supplied subscription memberships grant access.

Do not treat creator or author metadata as tenant ownership. Do not infer access from a resource's ID, a path parameter, or a request-supplied subscription ID. Resolve the real owning subscription from the resource or its creation context, then check the principal against that boundary.

## Keep policy decisions reusable

Use the shared `SubscriptionAuthorizer` for policy that spans resource modules. `Check(resource, author)` handles a loaded resource: it rejects a missing author, grants the configured global role, and otherwise delegates to the resource's `EnsureSubscriptionAccess`. The aggregate or projection owns the resource-specific ownership check. For collections, `AllowedSubscriptionIDs(author)` returns typed subscription IDs and whether the caller has global visibility. The application service uses that result to filter both rows and totals.

Pass the author explicitly through a protected command or query. The HTTP handler extracts it from authenticated context, but the application service must not secretly read it from context. A path or middleware check can reject a request early, but a protected use case must remain safe when invoked through another caller. Keep role policy and membership policy distinct. In particular, membership-based visibility does not grant system-administration actions such as managing subscriptions or their members.

For a resource lookup, load the resource once and check access before mutation or return: `Get → Check → Set`. For a collection, resolve allowed boundary IDs before querying: `Check → Get`. Do not query another module's aggregate to discover ownership. Use a projection containing the minimum ownership facts and an owned projection repository.

## Apply changes safely

When adding or changing a tenant-owned resource:

1. Establish which module owns the resource and the authoritative owner-to-boundary relation.
2. Verify how the authenticated principal's role and memberships are built and refreshed.
3. Identify every endpoint and non-HTTP caller that can reach the operation.
4. Put the policy in the shared authorization service and the resource's `EnsureSubscriptionAccess`, or in the distinct system-role policy when the operation is administration.
5. Pass the authenticated author explicitly to protected application use cases. Keep route middleware as an early gate, not the only authorization enforcement for a reusable use case.
6. For list operations, apply the same allowed-boundary predicate to the page and its total. An empty membership set must yield no tenant-owned rows. Global access must be represented explicitly, not confused with an empty set.
7. Preserve typed IDs across application and domain boundaries. Convert to strings only at SQL, criteria, or totals adapters that require strings.
8. For relation changes and cascades, preserve the child as the source of truth. Update a parent's read projection through its event reaction and normal load-behavior-save flow.

Return typed authorization errors from the policy or domain behavior and propagate them with `app_errors.AddTrace(err)`. Map raw infrastructure failures at the application boundary. Never turn a failed ownership check into an empty successful result for a single-resource request.

## Project reference

The current role, membership, token, listing, and deletion rules are documented in [authorization and subscriptions](../../../docs/architecture/authorization-and-subscriptions.md) and [ADR-005](../../../docs/adr/0005-set-backoffice-user-and-subscription-access.md). Follow the route and policy examples in [subscription resource routes](../../../internal/server/route_providers/backoffice.go), [SubscriptionAuthorizer](../../../internal/shared/domain_services/subscription_authorizer.go), and [resource ownership checks](../../../internal/bounded_contexts/backoffice/protected_resources/protected_resource.go).

When changing claims, route access, or API-visible behavior, update the architecture document and relevant contract or endpoint documentation. Keep examples specific to subscriptions while explaining the reusable boundary concept in account, organization, or tenant terms where it helps the design.
