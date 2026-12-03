---
name: adr
description: Write or update an Architecture Decision Record for gas-backoffice in docs/adr/. Use when the user asks to document a decision, "make an ADR", says something was decided or changed, or after an architectural change (bounded contexts, aggregates and ownership, endpoints, buses and outbox, persistence, authorization, cross-BC access) that is not yet recorded.
---

# Writing an ADR for gas-backoffice

ADRs live in `docs/adr/`. Write them in English, even when the user speaks Catalan, and explain what you
wrote to the user in their language. An ADR explains **why**; the code says what.

## Decide first: new ADR or follow-up

- A **new decision** gets a new number: the next one after the highest file in `docs/adr/`. List the folder;
  do not guess. If the folder does not exist yet, create it with `README.md` (the index) and start at `0001`.
- A **small consequence of a decision already recorded** is appended to that ADR as a section such as
  `## Follow-up: ...`. Do not edit what an accepted ADR originally decided. If the decision is reversed,
  write a new ADR and mark the old one `Superseded by ADR-NNN`.
- Before writing, read the ADRs on the same topic, `docs/adr/README.md`, and the older decisions in
  `CLAUDE.md` ("Decisions de disseny rellevants"), so you do not repeat or contradict one. When a new ADR
  replaces one of those older decisions, say so in the ADR and mark the section in `CLAUDE.md` as
  superseded, with a link to the ADR.

## Status

- `Proposed`: pending work, not yet implemented and not a rule (`AGENTS.md` says so). Use it when the user
  wants the plan recorded first, and include a `## Plan`.
- `Accepted`: implemented. Only write `Accepted` when the change exists in the code and `make lint` and
  `make test` pass.
- `Superseded by ADR-NNN`: replaced by a later decision.

## File and template

File name: `NNNN-short-kebab-title.md` (four digits). Title line: `# NNNN — Title`. The title is a sentence
that states the decision, for example "Keep optimistic concurrency only where a load-change-save cycle
exists".

```markdown
# NNNN — Title

Status: Proposed | Accepted

## Context
What was wrong or missing, with numbers or a real example. Name the causes you found, not only the symptom.

## Decision
What is decided, numbered, in order of importance. Give the reason for each item ("Why:").

## Alternatives considered
What was rejected and why, including the cheaper options.

## Consequences
What gets better, what gets worse (cost, risk, behavior change), what migration or data change it needs.

## Plan            (Proposed only)
## Verification    (Accepted: how it was checked, with the real result)
## Still open      (what is not decided or not done)
```

Keep it concise. Link code with relative paths such as `[scope.go](../../internal/...)` only when it helps.

## What makes an ADR here good

- **Evidence over opinion.** Measure before you argue: count the queries a request makes, read the SQL,
  run the flow. Say where each number came from. A claim you did not check is written as "not verified".
- **Name the conscious exceptions.** This project records deliberate deviations (a read cache on the parent,
  direct SQL joins between BCs, no optimistic concurrency in `security`). When the decision is an
  exception to a rule in `AGENTS.md`, say which rule, why the exception pays off, and when it should be
  revisited.
- **Honest about what went wrong.** Record what a real run caught that the tests missed, and any known gap
  you accepted. Do not write that something works if it was only tested with mocks; say which.
- **Say what stays as is.** If you leave something out on purpose (a migration of old rows, a missing
  endpoint, a known gap), list it under `Still open` so the next person sees it.
- **Respect the project rules.** Read `AGENTS.md`. If the decision creates a rule, add one line there.
- **Do not decide for the user.** If a choice is theirs (a trade-off between safety and simplicity, say),
  record both options and ask; do not write one as decided.

## After writing

1. Add a line to `docs/adr/README.md`: `- [ADR-NNN — Title](NNNN-title.md) · Status` (three digits in the
   index).
2. If it becomes a rule for contributors, add one line to `AGENTS.md`.
3. For code changes, run `make lint` and `make test`.
4. Tell the user, in their language, the ADR number and file, its status, what it records and what remains
   open. Do not commit unless they ask.
