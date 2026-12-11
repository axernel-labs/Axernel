# AGENTS.md

Guidance for any agent working in this repository. `CLAUDE.md` is a symlink to this file.

## What this is

Axernel UI: the web console for the Axernel agent execution platform. A person signs in, picks an organisation and a project, configures model providers, environments and agents, starts sessions, watches runs work live, replies, reads results and artifacts, and administers members, secrets, files, skill bundles, MCP connections and compute providers. React 19 SPA in a pnpm workspace. The backend is the Go server in this repository (this workspace lives at `frontend/`); the app talks to it over `/api/v1` (ADRs 8 and 9), and `make frontend` at the repository root builds it into `pkg/web/dist`, which the server embeds and serves.

## Architecture

- `../config/openapi.yaml` (the repository's spec, which `$ref`s `supervisor/openapi.yaml` for `RunEvent` and `AuditRecord`) is the single source for the API's shapes. `corepack pnpm --filter @axernel/web generate:api` reads it and writes `src/api/generated/types.ts`; never hand-edit it. `src/api/contract.ts` re-exports it.
- `apps/web/src/api/`: the only place that knows HTTP, SSE and paths.
  - `client.ts`: fetch with cookies, one shared refresh on a 401 and one replay, `APIError` into `PlatformRequestError` (`status`, `code`, `message`).
  - `scope.ts`: the current organisation and project ids, held per tab and seeded from `localStorage`, and the `organisationPath()` / `projectPath()` every resource module builds on.
  - One module per resource (`agents.ts`, `sessions.ts`, `runs.ts`, `model-providers.ts`, ...): plain async functions, one per endpoint, that re-export the schema types a screen uses (`export type Agent`). Lists return `Page<T>`; `listAll*` reads every page for pickers.
  - `sse/parse.ts` parses SSE frames; `sse/stream.ts` reads a run stream (`stream.end`, `stream.error`, `Last-Event-ID`) and never retries.
  - `mappers/` only where a screen needs a flattened shape (`mapUser`, `mapOrganisationMembership`).
  A page imports types from the resource module and enum constants from `@/api/contract`; never the client.
- `apps/web/src/**/calc/`: pure functions, no React, no network: connection backoff, schema-to-form derivation, answer shape, formatting, form state. Tested without a DOM.
- `apps/web/src/contexts/`: the current account, organisation and project. `OrganisationGate` and `ProjectGate` keep screens off the page until there is a scope, and remount them when it changes.
- `apps/web/src/components/ui`, `components/branded`: the design system (ADR 6). Update a primitive, never fork it. `packages/design-system` is a thin re-export barrel over both, built with tsup so the design system ships as a package.
- `apps/web/src/pages/*`, `components/<feature>/*`: one folder per screen family. A page loads with the resource module's functions in `useEffect` and keeps its own `'loading' | 'ready' | 'error'` status (the pattern every PoC page used); a hook is extracted only when two screens share the same loading. Every route is registered in `lib/routes.ts` and `app.tsx`.
- `apps/web/src/preview/`: MSW handlers that serve Storybook, unit tests and `VITE_PREVIEW=true corepack pnpm dev`, one file per resource in `preview/handlers/` with small base fixtures typed from the generated types, and shared ids in `preview/respond.ts`. They stand in for the backend and never own behaviour.
- Auth is same-origin HttpOnly cookies. The dev server proxies `/api` to `VITE_API_TARGET` (default `http://127.0.0.1:8000`), requests use `credentials: "include"`, no token is kept in browser storage and there is no platform URL setting (ADR 8).
- `.agents/skills/`: the repository's own skills, with `.claude/skills` as a symlink so any agent runner finds them.

## Commands

There is no global pnpm: every command goes through corepack.

| Task | Command |
|---|---|
| Install | `corepack pnpm install` |
| App against the backend | `corepack pnpm dev` |
| App on preview data | `VITE_PREVIEW=true corepack pnpm dev` |
| Generate API types | `corepack pnpm --filter @axernel/web generate:api` |
| Storybook | `corepack pnpm --filter @axernel/web storybook` |
| Unit and calc tests | `corepack pnpm test:run` |
| Story tests, headless Chromium | `corepack pnpm --filter @axernel/web test:stories` |
| Lint, typecheck | `corepack pnpm -r lint`, `corepack pnpm -r typecheck` |
| Production build into `pkg/web/dist` | `make frontend` at the repository root |

Gate before a slice is done: `corepack pnpm -r lint`, `corepack pnpm -r typecheck`, `corepack pnpm test:run`, the `post-feature-audit` skill, and a check of the flow in a browser against the real backend.

## Vocabulary

`.agents/refs/UBIQUITOUS_LANGUAGE.md` is the glossary; `docs/CONTEXT.md` fixes the words and the banned list. The backend is canon: the API's entity names are the words everywhere, screens and routes included (ADRs 9 and 10): Organisation, Project, Agent, Agent version, Environment, Environment version, Model provider, Configured model, Compute provider, MCP connection, MCP authorization, Skill bundle, File, Artifact, Secret, Session, Run, Checkpoint, Usage. Agents, environments (their own), secrets, sessions, project files and MCP authorizations belong to a project; model providers, configured models, compute providers, MCP connections, skill bundles and organisation files belong to the organisation. Template, engine, capabilities, revision, task and turn are not this API's words. Live activity stays the readable name for the run event stream. Session means the API's session; what a person signs into is an Account, and its cookies are a login session, never a Session.

## Engineering principles

**A Philosophy of Software Design.** Deep modules, narrow interfaces. Pull complexity down into the implementation; a page should not need to know how the event stream reconnects, how an idempotency key is minted or how a path is scoped to the current project. Information hiding: the HTTP client, the SSE parser and browser storage never leak past `src/api/`. Define errors out of existence where you can: closing a closed session is a no-op, applying an already applied event is a no-op, a checkpoint that was never requested is a state, not a failure. Strategic over tactical: when a copied component fights this domain, redesign the module, do not patch around it.

**Grokking Simplicity.** Separate actions, calculations and data. Run phase derivation, the run event reducer, pending submissions and idempotency keys, schema-to-form derivation, usage totals: all pure calculations in their own `calc/` file, tested without a DOM and without a network. Actions (fetch, SSE, storage) are thin and live at the edges. Stratified design: each layer calls only the layer below. Page, feature component, hook, api, generated types. A page never touches the HTTP client; it takes types from the resource module and only enum constants from `@/api/contract`. Immutable updates at data boundaries.

**99 Bottles of OOP, applied to TDD.** Red, green, refactor, one behaviour per step. Shameless green first: the simplest code that passes, even if duplicated. Then the flocking rules: find the things most alike, pick the smallest difference, make the simplest change that removes it. Introduce an abstraction only when a second concrete case exists. The second stream reader earns the interface, not the first. Prefer a lookup or polymorphism over a growing conditional, but only once the conditional has grown. Small, safe, reversible steps, with the tests green between each.

**Readable tests.** A test reads as a sentence: `it('marks every stage solid once the run reached a terminal status')`. Arrange with a named factory in the test file, act once, assert on behaviour and on rendered state, never on internals or on call counts of things we own. Fakes for the edges (MSW for the network, in-memory storage) rather than mocks, and no mocking library. One reason to fail per test. No shared mutable fixtures. On the frontend, stories are the component tests; a `play` only where it proves something the render does not.

Also:

- No magic strings. Every state, phase, role, event type and error code comes from the generated types: `SessionState`, `RunStatusPhase`, `RunEventType`, `AuditRecordType`, `ArtifactStatusPhase`, `RunUsageState`, `OrganisationRole`, `ProjectRole`, `EnvironmentOwner`, `ModelAPIFormat`, `ComputeProviderType`, `MCPAuthenticationType`, `SkillBundleSourceType`, `APIErrorCode`.
- No defensive nil-guards around required dependencies. If a value is required, let it be required and let the absence fail loudly.
- Comments state a constraint the code cannot say. Never history, never a restatement of the line below.
- No em dashes in anything a person reads.
- The shortest diff that works. No scaffolding for later, no config for a value that never changes. Mark a deliberate corner with a `ponytail:` comment naming the ceiling.
- Three states on every run screen, never merged: execution, connection, checkpoint.
- No attribution trailers on commits.

## Design

`.agents/docs/DESIGN.md` binds every visual decision; if a rule and the code disagree, the code is wrong. Storybook is the inventory of components a design may use.

## Testing

1. Unit and calc tests, jsdom: `pnpm test:run`.
2. Stories are the component tests. Run `pnpm --filter @axernel/web test:stories` when stories change; CI always does. A `play` only where it proves something the render does not.
3. There is no end to end suite. Each slice is checked by hand in a browser against the real backend.

Tests are not exhaustive. For new code:

- Test behaviour at the seams: the API client (refresh and replay, error parsing), mappers, `calc/` reducers and the event reducer.
- One focused test per non-trivial branch or parser. Use `it.each` for near-duplicate cases rather than one test per enum value.
- Do not test trivial getters, MSW internals or pages; pages are verified in the browser.

## Slices

One branch per slice, with small commits while working. Before merging run the `post-feature-audit` skill and fix what it finds, then squash the branch to one commit that names the slice and says in its body what it added, rebase on `main` and merge with `git merge --ff-only`. `main` reads as one commit per slice, in order. Commit subjects are imperative sentence case with no prefixes and no attribution trailers.

## Decision records

`docs/adr/NNNN-<slug>.md`. A reopened decision gets a new record.
