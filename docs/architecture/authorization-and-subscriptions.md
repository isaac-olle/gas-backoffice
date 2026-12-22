# Authorization and subscription access

This document describes the authorization model used by the backoffice. It is
the reference for the relationship between system roles, subscription roles,
memberships, JWT claims, and subscription endpoints.

The user manager owns users, subscriptions, memberships, and user sessions.
Backoffice owns client and resource configuration. Audit owns event and error
logs. Their route providers use `/v1/user_manager`, `/v1/backoffice` and `/v1/audit` base paths (ADR-023) and use
the user manager session for human requests. [ADR-021](../adr/0021-separate-user-management-backoffice-and-audit.md)

## Two authorization scopes

Authorization has two separate scopes:

1. **System scope** answers what the user can do across the whole backoffice.
2. **Subscription scope** answers what the user can do inside one subscription.

These scopes must not be collapsed into one role. A user can have one global
system role and different subscription memberships as the subscription context
changes.

## System roles

The system role is global to the user:

| System role | Meaning |
| --- | --- |
| `system_administrator` | Has global visibility and can perform system-level operations. |
| `subscription_user` | Has no global access; access comes from subscription memberships. |

`is_system` is not an authorization role. It describes that a record is
managed or protected by the system.

User provenance is stored on the `users` row itself:

```text
users.author_id
users.author_role
```

These fields identify who created the user and which role the creator had.
They are authorship metadata, not subscription access and not tenancy.

System administrators do not need a membership for every subscription. Their
global role grants access implicitly. This avoids creating one membership per
administrator and subscription and keeps the membership relation scoped to
users who need subscription access.

## Subscription roles and memberships

A membership belongs to the relationship between a user and a subscription:

```text
subscription_members(subscription_id, user_id, subscription_role)
```

The current subscription role is:

```text
user
```

The role is kept on the membership because future subscription-scoped roles
may include `tenant`, `viewer`, or `auditor`.

Membership existence and membership role are distinct concepts:

- membership existence grants access to the subscription;
- membership role controls what the user can do inside it.

System administrators may access subscriptions without a membership. General
users must have a membership for the requested subscription.

## JWT contract

JWTs expose the global role as `system_role`. The old generic `role` claim is
not part of the contract.

Protected backoffice routes require the signed payload claim
`typ: backoffice_access`. Session refresh requires `typ: backoffice_refresh`.
Existing browser sessions can renew an untyped access token with a valid
refresh cookie. See [ADR-007](../adr/0007-distinguish-backoffice-access-and-refresh-tokens.md).

The backoffice authentication service checks the session and verifies CSRF for cookie-authenticated
writes. The CSRF recovery query and logout command resolve the session from the cookies in their
application services. The HTTP adapters extract credentials, dispatch the request and write the response.

The backoffice receives an ID token issued by GAS. With the `email` scope, GAS carries the
provider's boolean `email_verified` claim into that token when the provider supplies it.
The backoffice requires `email_verified: true` before looking up the user and creating a session.

### System administrator token

```json
{
  "sub": "user-system-admin",
  "typ": "backoffice_access",
  "system_role": "system_administrator"
}
```

The token does not contain `memberships` or `subscription_ids`. The list of
subscriptions is deliberately not copied into a global administrator token.

### General user token

```json
{
  "sub": "user-general",
  "typ": "backoffice_access",
  "system_role": "subscription_user",
  "memberships": [
    {
      "subscription_id": "subscription-a",
      "subscription_role": "user"
    }
  ]
}
```

The token contains the memberships used by scoped authorization. At login and
on refresh, the backoffice reads the active user's current system role and the
memberships of active subscriptions from PostgreSQL before generating tokens.
Memberships already carried in an access token can be used until it expires.

Migration `20260101000018_rename_general_user_to_subscription_user` converts the legacy database
values `admin` and `tenant` to `system_administrator` and `subscription_user`.
New persistence and API code must use the public names documented here.

## Subscription listing

`GET /v1/backoffice/subscriptions` is available to both system roles.

- `system_administrator`: returns all non-deleted subscriptions.
- `subscription_user`: returns only subscriptions whose IDs are present in the
  user's memberships.

The endpoint remains available for a consistent server-side view even though
general users already carry their membership IDs in the JWT.

## Subscription deletion

`DELETE /v1/backoffice/subscriptions/:subscription_id` is available to system
administrators for non-system subscriptions. It returns `204` once the
subscription is soft deleted and `SubscriptionDeleted` is queued.

The outbox propagates that event to clients and protected resources.
Their deletion events cascade to client secrets and assertion keys, and to
scopes and signing key pairs respectively. Each child is soft deleted and
gets its own deletion event. Descendants can remain active while their
events are pending.

## Scoped subscription resources

Routes containing `:subscription_id` use the following authorization rule:

1. A system administrator is allowed by the global role.
2. A general user must have a membership for the requested subscription.
3. The membership role is used for subscription-scoped permissions.

This rule belongs in the authorization middleware or policy layer, rather
than being repeated as ad-hoc role checks in every handler.

## Events and projections

Subscription membership changes are domain events. The outbox delivers those
events to the user projection, which maintains `users.memberships` as a read
model containing the subscription ID and membership role.

`subscription_members` is the source of truth for membership. Login and
refresh read it directly. The outbox delivers changes to the projection in a
transaction that also acknowledges the event.

## Deliberate non-goals

The current model does not include:

- subscription administrator roles;
- a change-member-role use case;
- ownership transfer;
- memberships for system administrators;
- a system administrator role embedded in a subscription membership.

