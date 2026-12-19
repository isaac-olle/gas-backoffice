---
name: adr
description: Write or update an Architecture Decision Record for gas-backoffice in docs/adr/. Use when the user asks to document a decision, "make an ADR", says something was decided or changed, or after an architectural change (bounded contexts, aggregates and ownership, endpoints, buses and outbox, persistence, authorization, cross-BC access) that is not yet recorded.
---

# Writing an ADR for gas-backoffice

ADRs live in `docs/adr/`. Write them in English, even when the user speaks Catalan, and explain what you
wrote to the user in their language. The code says what; the ADR must make the reasoning behind the choice
clear enough that a future reader can understand why this direction was chosen over the others.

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
Explain the constraints and goals that matter to the decision (for example consistency, latency, complexity,
security boundary, operational cost, or compatibility). Separate observed facts from assumptions.

## Decision
What is decided, numbered, in order of importance. For each item, state the reason and the criterion it
serves ("Why:"). Explain the causal link: how this choice addresses the problem and why it fits the stated
constraints. Do not leave the reader to infer the rationale from the implementation description.

## Alternatives considered
What was rejected and why, including the status quo and simpler or cheaper options. Compare meaningful
alternatives against the same criteria used for the decision. For each one, say its benefit, its cost or risk,
and the specific reason it was not chosen. If an option was not investigated, say so; do not invent evidence
or imply an exhaustive evaluation.

## Consequences
What gets better and what gets worse (cost, risk, behavior change), why those trade-offs are acceptable,
and what migration or data change is needed. Call out new operational burden and failure modes, not only
implementation work.

## Plan            (Proposed only)
## Verification    (Accepted: how it was checked, with the real result)
## Still open      (what is not decided or not done)
```

Keep it concise. Link code with relative paths such as `[scope.go](../../internal/...)` only when it helps.
Concise does not mean omitting the reasoning. Prefer a short, concrete comparison over a decision with no
alternatives or a generic statement such as "this is simpler" without saying what becomes simpler and what
cost that creates.

## What makes an ADR here good

- **Make the choice explainable.** A reader should be able to answer: what problem forced a decision, which
  options were genuinely available, what criteria mattered, why the chosen option won, and what cost it
  accepts. If the ADR only describes the final design, it is incomplete.
- **Show the trade-off, not just the preference.** Explain why the chosen direction is better for this
  project's constraints, not universally better. Name what the rejected option would have done well and
  where it would fail or cost more in this case.
- **Keep rationale close to decisions.** Give each important decision its own "Why" explanation, and make
  the alternatives section reinforce those reasons. Avoid a detached rationale paragraph that does not map
  to the numbered decisions.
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

Before calling an ADR complete, review it against these questions:

1. Is the underlying problem and its cause concrete?
2. Are the decision criteria explicit and tied to project constraints?
3. Does every major decision explain why it was chosen?
4. Are realistic alternatives, including keeping the current behavior, compared fairly?
5. Are the accepted costs, risks, and follow-up work visible?

If the available evidence does not support a clear choice, write the ADR as `Proposed` and identify the
open trade-off. Do not turn missing analysis into a confident-sounding rationale.

## After writing

1. Add a line to `docs/adr/README.md`: `- [ADR-NNN — Title](NNNN-title.md) · Status` (three digits in the
   index).
2. If it becomes a rule for contributors, add one line to `AGENTS.md`.
3. For code changes, run `make lint` and `make test`.
4. Tell the user, in their language, the ADR number and file, its status, what it records and what remains
   open. Do not commit unless they ask.
