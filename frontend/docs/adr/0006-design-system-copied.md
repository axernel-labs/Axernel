# 6. The design system is copied, not depended on

Status: accepted, 2026-09-18

## Context

An earlier repo held the shell, `ui/` and `branded/` primitives, tokens, Storybook and MSW infrastructure that the owner wants reused.

## Decision

Copy `apps/web/src/components/ui`, `components/branded`, the shell components, `index.css`, `.storybook/` and the preview runtime into this repo. `.agents/docs/DESIGN.md` holds the binding design rules. `packages/design-system` re-exports the primitives so the design system ships as a package. No package dependency on the source repo.

## Consequences

Primitives evolve here; a fix in one repo does not flow to the other. Domain components are never copied; pages are written against the design rules.
