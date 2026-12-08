# 10. Screen vocabulary is the Axernel API's

Status: accepted, 2026-12-08. Supersedes ADR 7.

## Context

ADR 7 made the API's entity names the screen's words, but it was written against the earlier backend. It names "Revision" for an agent version and keeps Instruction, Engine (`harness`) and Template as screen words. This API has none of them: an agent has versions, a run takes an input and gives an output, and there are no templates or harnesses (ADR 9).

## Decision

The API's entity names are the words everywhere a person or a reader of the code meets them: screens, routes, components, files, issues and design prompts. `docs/CONTEXT.md` holds the current list (one word per concept, the routes, the banned words and the enums) and `.agents/refs/UBIQUITOUS_LANGUAGE.md` the glossary; this record does not repeat them.

- An agent or environment version is shown as "Version 3".
- A run's two blocks are **Input** and **Output**.
- Live activity stays the readable name for the run event stream.
- Template, engine, harness, capabilities, revision, instruction (for a run's input), task and turn are not this API's words.
- What a person signs into is the Account; Session is only the API's session.

## Consequences

One vocabulary for the API, the code and the screen, kept in one file. A word the API adds or drops is changed in `docs/CONTEXT.md` and in the code, not in a new record, unless the rule itself changes.
