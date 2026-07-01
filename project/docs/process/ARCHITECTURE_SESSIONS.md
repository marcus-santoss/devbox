# DevBox — Architecture Sessions

## Purpose

Architecture Sessions are the working format used to evolve DevBox without losing decisions in chat history.

Every important discussion should produce project artifacts.

## Session Goals

Each session should do one or more of the following:

- clarify a problem;
- compare alternatives;
- make a decision;
- update the roadmap;
- create or update ADRs;
- update the current project state;
- add future ideas to backlog;
- produce implementation tasks.

## Session Flow

```text
Problem
  ↓
Context
  ↓
Alternatives
  ↓
Trade-offs
  ↓
Decision
  ↓
Artifacts
```

## Required Outputs

After every meaningful session, update at least one of:

- `CURRENT_STATE.md`
- `DECISION_LOG.md`
- `docs/adr/*`
- `docs/roadmap/*`
- `docs/backlog/FUTURE_IDEAS.md`
- `docs/specifications/*`

## When to Create an ADR

Create an ADR when the decision affects:

- the domain model;
- catalog format;
- renderer architecture;
- provider model;
- CLI design;
- testing strategy;
- storage;
- versioning;
- scope limits;
- security;
- cloud support.

## When Not to Create an ADR

Do not create an ADR for:

- small implementation details;
- temporary experiments;
- naming of internal variables;
- tasks already covered by an existing ADR.

## Session Discipline

Architecture Sessions must protect the project from scope creep.

Every new idea should be classified as:

```text
Now
Next
Later
Never
```

Only `Now` items should influence current implementation.

## Rule

If an idea is interesting but not necessary for the current milestone, it goes to:

```text
docs/backlog/FUTURE_IDEAS.md
```

## Recommended Prompt for Codex

When starting a local implementation session, provide Codex with:

1. `CURRENT_STATE.md`
2. relevant ADRs
3. the current milestone from the roadmap
4. the exact files to modify
5. the expected test command
6. the coverage requirement

Example:

```text
Read CURRENT_STATE.md and ADR-0019.
Implement the Service manifest loader in Go.
Do not implement Stack or Architecture yet.
Add unit tests.
Maintain minimum 90% coverage.
```
