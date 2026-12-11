---
name: post-feature-audit
description: Audit a finished slice before it is merged. Runs typecheck, lint and tests on the changed code, checks spec drift, glossary, layering and dead code, then does one readability pass against the engineering principles. Use when a slice or feature branch is done, or when the user says "audit this branch".
---

Audit the current branch against `main`. One pass, run by you, from the repo root. No subagent fan-out.

Scope is the changed files: `git diff --name-only main...HEAD`. Every step below looks only at those files unless it says otherwise. Report paths relative to the repo root.

## 1. Typecheck, lint, tests

```bash
pnpm -r typecheck && pnpm -r lint && pnpm --filter @axernel/web exec vitest run --project unit --changed main
```

Fail on any error. Run `pnpm --filter @axernel/web test:stories` as well when a `*.stories.tsx` file or a design system component changed.

## 2. Spec drift

```bash
pnpm --filter @axernel/web generate:api && git diff --exit-code
```

The generated types must not change. Then check that every path, field and enum used by changed files under `apps/web/src/api/` exists in `api/openapi.yaml` at the repository root. That file is the single source.

## 3. Glossary

Grep the changed files for the banned words listed in `docs/CONTEXT.md` and `.agents/refs/UBIQUITOUS_LANGUAGE.md`. Backend-sense uses (`/workspace`, `EnvironmentTool`, `ResultResponse`, `kind: result`) are allowed; UI synonyms are not.

## 4. Layering

- `calc/` imports no React and no network code.
- Nothing outside `src/preview/` imports from it.
- New UI is built from `components/ui` and `components/branded`; a new branded component has a story.

## 5. Dead code

```bash
pnpm dlx knip
```

Report only findings in changed files: unused exports, files and dependencies.

## 6. Readability pass

Read each changed file top-down once, as its next reader. Apply the principles in `AGENTS.md`:

- **Philosophy of Software Design**: does a page or component know about fetch, SSE reconnect, storage, wire field names or idempotency keys? Any shallow pass-through module or wide interface? Any error that could be a no-op or a state?
- **Grokking Simplicity**: any calculation inside a component or hook that belongs in `calc/`? Any layer skipped downward, such as a page calling the client? Any mutation at a data boundary?
- **99 Bottles**: an abstraction with one concrete case? A conditional grown enough to become a lookup? Duplication removed too early?
- **Also list**: magic strings instead of generated enums, defensive nil-guards, comments that restate code, em dashes, scope creep. Tests follow the Testing section of `AGENTS.md` and read as sentences.

## Output

Pass or fail per step, with file and line for each failure, then one line: the verdict, and what must change before merge.
