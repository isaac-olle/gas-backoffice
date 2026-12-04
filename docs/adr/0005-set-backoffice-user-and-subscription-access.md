# 0005 — Set backoffice access for users and subscriptions

Status: Accepted

## Context

System administrators need to manage subscriptions and user accounts. Subscription users need to see their own subscriptions and manage their own account. The frontend calls `GET /v1/backoffice/users/me` to complete sign-in and identify the authenticated user.

## Decision

All routes below require authentication. Paths are relative to `/v1/backoffice`.

| Route | Authorization |
| --- | --- |
| `POST /subscriptions`, `PUT /subscriptions/:subscription_id`, `DELETE /subscriptions/:subscription_id` | `system_administrator` |
| `POST /subscriptions/:subscription_id/members/:user_id`, `DELETE /subscriptions/:subscription_id/members/:user_id` | `system_administrator` |
| `GET /subscriptions` | `system_administrator` sees all active subscriptions. `subscription_user` sees only active subscriptions in the authenticated author's memberships. |
| `GET /users` and every operation under `/users/:user_id` | `system_administrator` |
| `GET /users/me`, `PATCH /users/name`, `DELETE /users` | Both roles can act on their own account. The server takes the target user ID from the authenticated author. |

Enforce role restrictions in the API middleware. Filter subscription lists in the repository using the authenticated author's membership IDs. Resolve the user ID for self-service on the server. [Subscription routes](../../internal/server/route_providers/backoffice_subscriptions.go), [user administration routes](../../internal/server/route_providers/backoffice_admins.go) and [self-service routes](../../internal/server/route_providers/backoffice_users.go).

## Alternatives considered

Requiring `system_administrator` across both route groups would prevent subscription users from listing their own subscriptions and break the current sign-in flow. Letting callers select a target user for self-service would require a separate ownership check on every route.

## Consequences

Users can manage their own account and see their assigned subscriptions. Global searches, subscription changes and operations targeting another user require the administrator role.

## Verification

Checked the authentication and role middleware on the route groups, the subscription query's membership filter and the authenticated user ID used by the self-service handlers. The subscription and user handler unit tests and the subscription listing service tests passed.
