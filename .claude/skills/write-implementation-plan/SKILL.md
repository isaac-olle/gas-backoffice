---
name: write-implementation-plan
description: Write or review implementation plans that connect the requested feature to the concrete code, contracts, data changes, and acceptance checks needed to ship it. Use when asked for an implementation plan, a technical design ready to implement, or more implementation detail in an existing plan.
---

# Write an implementation plan

Produce a plan that another developer can implement from the repository. Follow the project conventions and the user's agreed decisions. Write or update the plan where the repo keeps plans, or use the format the user requested. Keep proposed work separate from work already completed.

## Trace the feature through the code

1. State the observable behavior, affected entry points, and acceptance criteria. Include concrete examples where behavior at a boundary can be misunderstood: request and response, visibility, empty state, errors, or a lifecycle transition.
2. Read the current source for each affected flow. Trace the entry point through the handler, use case, domain behavior or projection, repository, and persistence or external system. Read composition and event registration when they are part of the flow. Verify existing paths and symbols before naming them. Mark proposed names and files as new.
3. Give each behavior a concrete implementation step. For each changed component, state its module, file or directory, type or method, and responsibility. Show proposed signatures or small SQL or JSON examples where they settle an important choice. Identify where dependencies are wired, where authorization or validation happens, and how errors or state travel back to the caller.
4. Choose the simplest model that fits the responsibility. Explain decisions with consequences, such as a projection versus an aggregate or a repository operation versus a separate use case. Reuse existing use cases and contracts where appropriate. Add abstractions only for a responsibility identified in the plan.

## Cover writes, reads, and rollout

When a plan introduces a setting, policy or catalog, use [choose-value-source](../choose-value-source/SKILL.md) and trace the chosen source through bootstrap or persistence to its consumer.

For changes that persist or project data, specify the source of truth, schema, column types, keys, constraints, and any indexes justified by the queries. Trace creation, updates, deletion, and pre-existing records where relevant. Identify transaction boundaries, retries, concurrent writes, and partial failures. For events, name the producers, event types and required payload, handler files, registration point, and the rule for replay or deduplication. Say how the read path handles missing or stale derived data. Plan the migration, backfill, and recovery when the data needs them.

For contract changes, map the impact through all known consumers. Specify compatibility and deployment order when old and new versions can coexist. For an HTTP list, cover parsing, filters, ordering, repository query, response, and client behavior as one flow.

## Finish with implementable steps

- Order the work by dependency. Each step should identify what changes and what demonstrates that the step is complete.
- Map the acceptance criteria to concrete checks at the right boundary. Include failure cases that could change the feature's outcome. Planning verification does not require running the tests.
- Label unresolved decisions and state what they affect. Resolve routine choices from the code and the conversation. Ask only when the answer materially changes the design.
- Before delivering, walk through a normal operation from entry point to observable result and back through any data or event dependencies. Check that the plan accounts for every affected behavior, including the changes needed by its consumers. When discussion settles a decision, update the plan itself so the next implementer can find it.
