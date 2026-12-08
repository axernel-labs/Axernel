# 9. The console targets the Axernel backend

Date: 2026-12-08

## Status

Accepted. Supersedes the API-specific parts of ADRs 2, 3 and 4; ADRs 6, 7 and 8 still hold.

## Context

The console was copied from a proof of concept that talked to a different API: agents built from templates, one OpenCode engine, a capabilities endpoint, a single implied org per account, and agents with revisions edited under `If-Match`. The Axernel backend (`config/openapi.yaml`) is a different contract.

## Decision

The console talks only to `config/openapi.yaml`, regenerated into `src/api/generated/types.ts`. What changed:

- **No templates.** An agent pins an **Environment version** (image, resources, variables, tools) and a **Configured model** on a **Model provider**. Environments are owned by the platform or the project.
- **No engine.** There is no harness choice to show.
- **One public config endpoint.** Nothing gates sending on a platform flag; a refusal arrives as an `APIError` on the request itself. Before sign-in, `GET /api/v1/config` says whether GitHub sign-in and sign-up are on, read once per page load.
- **Organisations are explicit.** An account belongs to several, listed by `/users/current/organisations`. The sidebar has an organisation switcher and a project switcher; both selections are ids in `localStorage`. Organisation resources (model providers, configured models, compute providers, MCP connections, skill bundles, organisation files, members) live under `/organisations/{orgId}`, project resources under `/projects/{projectId}`.
- **Versions are explicit.** Agents, environments, secrets and skill bundles save a new numbered version on every edit. An edit sends the `baseVersion` it started from and a stale one is refused with 409 `conflict`; there are no ETags. Sessions pin an agent version.
- **Errors are flat.** `APIError` is `{ code, message }`, with no request id and no field details.
- **Run events** are `RunEvent` frames with `stream.end` and `stream.error`, plus a second audit stream; runs have phases (`Pending` to `Completed`, `Failed` or `Cancelled`), a submission (result, questions or unable to complete), can be cancelled, and sessions can require an action (a reply).

## Consequences

- PoC screens, components, calc modules, mappers and preview handlers for templates, capabilities, the OpenCode activity adapter and revisions are gone; feature work rebuilds screens on the new modules, using the PoC (`stackdome-org/agentexecution/frontend`) only as a visual reference.
- Every resource has one module in `src/api/` and one preview handler file in `src/preview/handlers/`.
- The glossary and `docs/CONTEXT.md` use this API's words; "agent version" is no longer banned.
