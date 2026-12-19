# Architecture decision records

- [ADR-001 — Make aggregate creation atomic](0001-make-aggregate-creation-atomic.md) · Accepted
- [ADR-002 — Guard aggregate updates with optimistic concurrency](0002-guard-updates-with-optimistic-concurrency.md) · Accepted
- [ADR-003 — Acknowledge outbox events after delivery](0003-acknowledge-outbox-events-after-delivery.md) · Accepted
- [ADR-004 — Cascade soft deletes with domain events](0004-cascade-soft-deletes-with-domain-events.md) · Accepted
- [ADR-005 — Set backoffice access for users and subscriptions](0005-set-backoffice-user-and-subscription-access.md) · Accepted
- [ADR-006 — Keep the outbox as an outgoing buffer](0006-keep-outbox-as-an-outgoing-buffer.md) · Superseded by ADR-017
- [ADR-007 — Distinguish backoffice access and refresh tokens](0007-distinguish-backoffice-access-and-refresh-tokens.md) · Accepted
- [ADR-008 — Rotate backoffice refresh tokens on use](0008-rotate-backoffice-refresh-tokens-on-use.md) · Accepted
- [ADR-009 — Validate and consume client assertions before issuing tokens](0009-validate-and-consume-client-assertions.md) · Accepted
- [ADR-010 — Bind federated login to the browser](0010-bind-federated-login-to-the-browser.md) · Accepted
- [ADR-011 — Limit backoffice sessions to eight hours](0011-limit-backoffice-session-lifetime.md) · Accepted
- [ADR-012 — Store backoffice sessions and active tokens in Valkey](0012-store-backoffice-sessions-in-valkey.md) · Superseded by ADR-013
- [ADR-013 — Store backoffice sessions in PostgreSQL](0013-store-backoffice-sessions-in-postgresql.md) · Accepted
- [ADR-014 — Project totals for backoffice lists](0014-project-totals-for-backoffice-lists.md) · Accepted
- [ADR-015 — Increment log totals after commit](0015-increment-log-totals-after-commit.md) · Accepted
- [ADR-016 — Acknowledge outbox delivery after subscriber progress](0016-acknowledge-outbox-delivery-after-subscriber-progress.md) · Proposed
- [ADR-017 — Store failed event deliveries per subscriber](0017-store-failed-deliveries-per-subscriber.md) · Proposed
- [ADR-018 — Register event subscribers in the shared registry](0018-register-event-subscribers-in-the-shared-registry.md) · Proposed
