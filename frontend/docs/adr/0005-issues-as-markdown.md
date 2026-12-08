# 5. Issues are markdown files, slices are branches

Status: superseded. Slices are branches merged fast-forward to `main`; issues are not kept in the repo. Accepted 2026-09-18; text kept as it was decided.

## Context

The GitHub integration was unavailable at kickoff and the owner wants issues an agent can pick up from the repo.

## Decision

One file per slice under `docs/issues/`, template in `docs/agents/issue-tracker.md`. One branch per slice stacked on the previous one, one gate before merge, no attribution trailers on commits.

## Consequences

Issues travel with the code and are reviewable in the same diff. Moving them to GitHub is one `gh` command per file.
