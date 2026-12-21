---
name: fix-reported-failure
description: Fix a specific linter error or failing test when the user supplies its diagnostic, with the smallest useful verification.
---

# Fix a reported failure

Use the supplied diagnostic to locate the file, linter rule or failing assertion. Read the nearby code and its contract. Compare the reported revision with the current code when the failure may already be fixed. Make the smallest change that corrects the cause and preserve the behavior checked by the test.

- For a mechanical lint error with an exact location, inspect the edited lines or use a direct check for that rule. A line-length error can be verified by measuring the changed lines.
- For a named test failure, inspect that test and the code it exercises. When execution is needed, run the exact test in its package with an anchored `go test -run '^TestName$' ./path/to/package` filter. Add the build tag and use an available disposable dependency if the test requires them. If a local prerequisite is missing, report that constraint and let CI run the test.
- Skip execution when source inspection or a direct check establishes the fix. Run the full linter or test suite only when the user asks for that broader verification. A reported failure alone authorizes focused verification.

Report the fix and the verification actually performed. If CI has yet to confirm the correction, state that status.
