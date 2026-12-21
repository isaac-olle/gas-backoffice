---
name: choose-value-source
description: Choose between a code constant, deployment configuration and persisted domain data when designing or implementing a value, catalog or policy.
---

# Choose a value's source

Start with a concrete change. Who may make it, for which installations or entities, and when must it take effect? Ask whether two installations running the same release should legitimately choose different values. Differences between development and production are evidence for configuration when an operator owns the choice. Differences caused by each environment having its own clients or test fixtures can instead point to domain data.

| Source | Choose it when | GAS example |
| --- | --- | --- |
| Code | The value identifies behavior defined by the software or a protocol. Changing its meaning requires coordinating producers and consumers in a release. Keep its definition with the owning module or existing shared vocabulary. | The permission name `scopes:read` identifies an operation the API implements. [Scope constants](../../../internal/shared/domain/vo/scope_names.go) |
| Deployment configuration | An operator should be able to run the same build with different settings. State when the process reads the value and validate it at that boundary. Supply secret values through the deployment's secret mechanism. | The backoffice uses the protocol URL and cookie origins configured for its installation. [Configuration](../../../config/config.yaml) |
| Domain data | An authorized user or use case changes the value for a client, subscription or resource as part of normal operation. Persist it through the owning aggregate and repository. | Granting a client access to a scope changes the scope's allowed clients. [Grant use case](../../../internal/bounded_contexts/backoffice/scopes/application/add_allowed_client/service.go) |

For a catalog, consider its names, the selected entries and the assignments separately. A fixed vocabulary can support an operator-selected subset or client-specific grants. Constructor injection tells you how a dependency reaches a service. Trace it one step further to establish who supplies the value and why. A different value needed only by a unit test can be supplied by that test.

Record the choice where the design is being made. Name the source, the owner of the change and one concrete consequence of choosing it. If two sources are plausible, identify the requirement that would change the decision.
