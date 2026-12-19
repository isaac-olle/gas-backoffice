# 0018 — Register event subscribers in the shared registry

Status: Proposed

## Context

`SubscriptionManager` only forwarded subscriber registration to `SubscriberRegistry` and built the in-memory bus. It duplicated the registry's responsibility and hid bus construction in a wrapper. The bootstrap already knows the event transport and can share one registry between module registration and the in-memory bus.

## Decision

1. Remove `SubscriptionManager`. The bootstrap creates one `SubscriberRegistry`, passes it to modules that register event handlers, and injects the same instance into `InMemoryEventBus`.
2. Keep the registry focused on registering and resolving in-memory subscribers. The bootstrap constructs the bus and its failover chain directly.
3. If another transport such as RabbitMQ is introduced, add a subscription composition layer that routes each subscriber registration to its selected transport. Do not retain a manager before that routing responsibility exists.

## Alternatives considered

- Keep `SubscriptionManager` as a wrapper around the registry. This preserves a future extension point but currently duplicates registration and bus construction without selecting among transports.
- Remove the registry and keep the map inside the bus. This prevents the failed-delivery use case from resolving a subscriber independently of the bus.

## Consequences

The bootstrap owns registry construction and bus wiring. Modules depend on the domain registry contract. A future multi-transport composition layer will need to define how a subscriber registration selects a transport and how recovery addresses that transport.

## Still open

- The failed-events pull use case and its acknowledgement behavior remain separate work.
- This ADR is Proposed until lint and tests are run.
