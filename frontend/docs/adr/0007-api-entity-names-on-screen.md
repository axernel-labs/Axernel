# 7. API entity names on screen

Status: superseded by ADR 10 (`0010-current-screen-vocabulary.md`). Accepted 2026-09-18 (superseded ADR 2); text kept as it was decided.

## Context

ADR 2 gave every entity two names: Task and Turn on screen, session and run in the contract and `src/api/`, with mappers translating at the boundary. The same split covered agent version against revision, and saved continuation state against checkpoint. Anyone reading the platform's documentation and then this product had to hold both sets, and every issue, prompt and review comment had to pick a side.

## Decision

The API's entity names are the words, everywhere: screens, routes, component and file names, issues and design prompts.

- Task becomes Session. Routes are `/sessions`, `/sessions/new`, `/sessions/:id`; the sidebar item reads Sessions and its badge counts sessions with an active run.
- Turn becomes Run.
- Saved continuation state and continuation state become Checkpoint. The third of the three states on a run screen is the checkpoint, and `CheckpointError` is the Checkpoint error. Continuation keeps only the places the API uses it: the `sessionContinuation` capability and the `continuation_unavailable` conflict code.
- Agent version becomes Revision, shown as "Revision 3".

Four screen words stay, because the API has no word a person can read: `input.data` is the Instruction, `response.value` is the Answer, the run event stream is Live activity, and `harness` is labelled Engine. Time limit, Account, Template, Agent and Sandbox are unchanged. Status values keep their human wording, read from the enums. The glossary is `.agents/refs/UBIQUITOUS_LANGUAGE.md`; the banned list is `docs/CONTEXT.md`.

## Consequences

One vocabulary for the API, the code and the screen. A person reading the platform's documentation and a person reading this product see the same words, and a mapper no longer has to be consulted to know what a screen is showing.

The cost is that the screen now carries words chosen for an API, not for a reader. "Session" is the sharpest: everyday software calls a sign-in a session, and here it is a conversation with an agent. The thing a person signs into is the Account, and no screen, copy or component may call that a session. "Run" is also a common verb, so prose about a run working says works or executes, never "the run runs".

`apps/web/src/api/mappers/` keeps its job minus the renames: it flattens wire shapes into the shapes screens consume. Components may now name contract entities directly.
