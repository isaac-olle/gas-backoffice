---
name: post-task-tests
description: Select and run relevant Go checks for changes to application behavior, event handlers, HTTP middleware or persistence.
---

# Verify the changed behavior

Use the affected caller and its contract to choose coverage. Follow the scope of verification requested and the applicable repository rules.

When the user supplies a specific linter or test failure, follow [fix-reported-failure](../fix-reported-failure/SKILL.md) for the scope of verification.

- Exercise aggregate invariants and value object validation through the application service. Check the returned error, persisted state and recorded events. Use an external test package and the neighboring `*_unit_test.go` and `mother_unit_test.go` conventions.
- For HTTP handlers and middleware, exercise the request, context passed downstream, status and response. For event reactions, assert the actual effect of the subscriber, including what happens when its write fails.
- Use module mocks for unit tests. Use `*_integration_test.go` and the real storage adapter to verify SQL, rollback, migrations or concurrent writes. Register cleanup for created resources.
- Run lint before tests with the repository Makefile. Include affected `_event_handlers` packages explicitly when invoking Go directly because recursive package patterns skip directories starting with an underscore. Report the commands run and any failures.
