# 2. Screen vocabulary: Agent, Task, Turn

Status: superseded by ADR 7 (`0007-api-entity-names-on-screen.md`). Accepted 2026-09-18; text kept as it was decided.

## Context

The API says agent, session, run. The consumption guide proposes assistant, task, turn for the UI. The reference product says harness and task.

## Decision

On screen and in component names: Agent, Task, Turn, Instruction, Answer, Live activity, Saved continuation state. API names stay in the contract package and `src/api/`; mappers rename. Full glossary in `.agents/refs/UBIQUITOUS_LANGUAGE.md`.

## Consequences

Two names per concept, one boundary where they meet. Nobody types `SessionStatus` in a component. "Assistant" and "harness" (as the reusable thing) never appear on screen.
