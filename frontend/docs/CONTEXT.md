# Context

Single bounded context. The glossary is `.agents/refs/UBIQUITOUS_LANGUAGE.md`; this file only fixes how the words appear in code and on screen.

## One word per concept

The backend's entity names are the words, everywhere: screens, routes, components, pages, api modules and the generated types (ADR 9, ADR 10). One screen word differs: a skill bundle is a **Skill** (ADR 11).

| Word | On screen | In code (api module) | In the generated types |
|---|---|---|---|
| Account | Account | `Account` (`api/auth.ts`) | `User` |
| Organisation | Organisation | `OrganisationMembership`, `Organisation` | `Organisation`, `OrganisationRole` |
| Project | Project, Projects | `Project` | `Project`, `ProjectRole` |
| Member | Members | `OrganisationMember`, `ProjectMember` | same |
| API token | API token | `APIToken` (`api/users.ts`) | `APIToken`, `APITokenGrant` |
| Agent | Agent | `Agent` | `Agent` |
| Agent version | Version, "Version 3" | `AgentVersion` | `AgentVersion` |
| Environment | Environment | `Environment` | `Environment`, `EnvironmentOwner` |
| Environment version | Version | `EnvironmentVersion` | `EnvironmentVersion` |
| Model provider | Model provider | `ModelProvider` | `ModelProvider`, `ModelAPIFormat`, `ModelProviderOwner` |
| Configured model | Model | `ConfiguredModel` | `ConfiguredModel`, `ConfiguredModelOwner` |
| Compute provider | Compute provider | `ComputeProvider` | `ComputeProvider`, `ComputeProviderType` |
| MCP connection | MCP connection | `MCPConnection` | `MCPConnection`, `MCPAuthenticationType` |
| MCP authorization | Authorization | `MCPAuthorization` | `MCPAuthorization` |
| Skill bundle | Skill, Skills | `SkillBundle` | `SkillBundle`, `SkillBundleSourceType` |
| Secret | Secret | `Secret`, `SecretVersion` | same |
| File | File | `PlatformFile` (the DOM owns `File`) | `File` |
| Artifact | Artifact | `Artifact` | `Artifact`, `ArtifactStatusPhase` |
| Session | Session, Sessions | `Session` | `Session`, `SessionState` |
| Run | Run, Runs | `Run` | `Run`, `RunStatusPhase` |
| Checkpoint | Checkpoint | `checkpoint` | `RunCheckpoint`, `checkpointEnabled` |
| Usage | Usage | `SessionUsage`, `run.usage` | `RunUsage`, `SessionUsage`, `RunUsageState` |
| Live activity | Live activity | `streamRunEvents` | `RunEvent`, `RunEventType` |

On a run the two blocks are labelled **Input** and **Output**: the run's `spec.input` and its `status.submission`.

## Routes

`lib/routes.ts` is the list; `app.tsx` mounts every one.

| Scope | Routes |
|---|---|
| Signed out | `/sign-in`, `/sign-up`, `/auth/callback` (GitHub returns here), `/login` (GitHub failure, redirects to `/sign-in?auth_error=`) |
| Project (behind `ProjectGate`) | `/home`, `/run`, `/sessions`, `/sessions/:sessionId`, `/agents`, `/agents/new`, `/agents/:agentId`, `/agents/:agentId/edit`, `/environments`, `/environments/new`, `/environments/:environmentId`, `/environments/:environmentId/edit`, `/secrets`, `/files`, `/usage`, `/project-settings` |
| Organisation | `/mcp-connections`, `/mcp-connections/:connectionId`, `/skills`, `/organisation-settings` |
| Account | `/api-tokens`, `/account` |

The two settings pages keep their tab in `?tab=`.

## Scope

The organisation and project the screens are scoped to are ids in `localStorage` (`api/scope.ts`), chosen in the sidebar's switcher. Resource modules read them: a page calls `listAgents()`, never builds a path. Organisation screens need no project; `/mcp-connections` reads `useCurrentProject()` to show the current project's authorizations when there is one.

## Mappers

`apps/web/src/api/mappers/` does not rename entities. It flattens a wire shape only where a screen needs a different one: `mapUser` (the stored Account) and `mapOrganisationMembership` (the switcher's row). Everything else is the API's own type, re-exported by its resource module.

## Banned on screen

Template, engine, harness, capabilities, revision (this API has versions), task, turn, job, workflow. Login (the screen is Sign in; the acts are sign in and sign out). Org as a word a person reads (say Organisation).

Session means the API's session. Nothing about signing in is called a session; that is the Account and its login session.

Banned everywhere a person reads output, including commits, issues and pull request bodies: em dashes.

## Enums

Every state, phase, role, event type and error code comes from the generated types in `@/api/contract`. Never a string literal in a component. Fields the spec types as plain strings so new values do not break clients (`Session.state`, `RunUsage.state`, `SessionRequiredAction.type`, `APIError.code` on the wire) are compared against the generated enum and must render an unknown value without failing.

- `SessionState`: `idle`, `running`, `requires_action`, `closed`.
- `RunStatusPhase`: `Pending`, `Preparing`, `Running`, `Publishing`, `Completed`, `Failed`, `Cancelled`.
- `RunEventType`: `session.ready`, `execution.started`, `assistant.reasoning`, `assistant.message`, `tool.started`, `tool.completed`, `execution.finished`. The stream also sends `stream.end` and `stream.error` frames, handled in `api/sse/stream.ts`.
- `ArtifactStatusPhase`: `Pending`, `Available`, `Failed`.
- `RunUsageState`: `pending`, `recorded`, `unavailable`.
- `OrganisationRole`: `admin`, `member`. `ProjectRole`: `viewer`, `agent_runner`, `editor`, `admin`.
- `EnvironmentOwner`, `ModelProviderOwner`, `ConfiguredModelOwner`: `platform` or the owner's scope.

## Three states, never merged

Execution (run phase), connection (connected, reconnecting, unavailable) and checkpoint are separate facts and separate UI elements on every screen that shows a run.
