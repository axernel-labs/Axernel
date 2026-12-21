# Ubiquitous Language

Axernel UI is the web console for the Axernel agent execution platform (`config/openapi.yaml` at the repository root is the backend spec). The backend's own entity names are the words used everywhere: on screen, in routes, in component and file names, and in issues. The Spec column names the schema or field a term comes from. A few things the API has no word for keep a screen word, and those are marked.

## Access

| Term | Spec | Definition | Aliases to avoid |
|------|------|-----------|-----------------|
| **Account** | User | The signed-in person: id, name, email. Created by sign up, read from `/users/current`. | User (on screen), login, profile |
| **Organisation** | Organisation | The tenant. Owns projects, members, model providers, configured models, compute providers, MCP connections, skill bundles and organisation files. An account belongs to one or more, listed by `/users/current/organisations`. Spelled with an s. | Org (on screen), workspace, team, tenant |
| **Organisation role** | OrganisationRole | `admin` or `member`. The last admin cannot be removed or demoted (`last_organisation_admin`). | Permission |
| **Project** | Project | A named container inside an organisation. Agents, environments (its own), sessions, runs, secrets, project files and MCP authorizations belong to one project. Sign up creates a Default project. | Workspace, folder |
| **Project role** | ProjectRole | `viewer`, `agent_runner`, `editor`, `admin`. | Permission |
| **Member** | OrganisationMember, ProjectMember | An account's membership in an organisation or project, with its role and when it joined. | User, seat |
| **Login session** | axernel_access_token, axernel_refresh_token | The HttpOnly cookies set at sign in, sign up and refresh. Held by the browser, never readable by the app, and never called a session on screen. | Session, token |
| **API token** | APIToken | A personal bearer token for scripts, scoped to one organisation, some of its projects and a set of grants. Its secret is shown once, at creation. | Key, credential |
| **Grant** | APITokenGrant | One permission an API token carries, as `resource:action` (`runs:read`). | Scope, permission |
| **Request error** | APIError | The platform refusing a request: a `code` (`APIErrorCode`, plain string on the wire) and a `message`. | Execution error |
| **Page** | Pagination | One slice of a list: `page`, `pageSize` (at most 100), `total`, `totalPages`. | Cursor |
| **Idempotency key** | Idempotency-Key | Required on run creation: the same key on a retry returns the same run instead of starting a second. | Nonce |

## Models and compute

| Term | Spec | Definition | Aliases to avoid |
|------|------|-----------|-----------------|
| **Model provider** | ModelProvider | An endpoint that serves models: API format, base URL and write-only credentials. Owned by the platform or the organisation. Renamed, credentials rotated, retired (202, finished in the background). | Model, LLM, vendor |
| **API format** | ModelAPIFormat | `openai-chat-completions` or `anthropic-messages`. | Protocol |
| **Configured model** | ConfiguredModel | One upstream model (`modelId`) on a provider, with limits, capabilities and pricing. What an agent references (`configuredModelId`). Retired when no agent uses it. | Model provider, LLM |
| **Pricing** | ModelPricing | Decimal US dollar prices per million input, output, cache-read and cache-write tokens. Drives run cost. | Rates |
| **Compute provider** | ComputeProvider | Where sessions run: `docker`, `modal` or `opensandbox`, with lifetime and idle timeout. Owned by the organisation. The API can create and read one, not list them yet. | Runtime, cluster |

## Building an agent

| Term | Spec | Definition | Aliases to avoid |
|------|------|-----------|-----------------|
| **Environment** | Environment | A sandbox definition: image, CPU and memory, plain variables, declared tools. Owned by the platform or by the project. | Template, image, container |
| **Environment version** | EnvironmentVersion | One immutable numbered version of an environment. Every edit (with its `baseVersion`) saves a new one. An agent pins one (`environmentVersionId`). | Revision |
| **Agent** | Agent | A named, project-scoped definition of how work gets done: configured model, environment version and spec. | Assistant, bot |
| **Agent version** | AgentVersion | One immutable numbered version of an agent. Every edit (with its `baseVersion`) saves a new one; a session pins one (`agentVersionId`). | Revision, draft |
| **Agent spec** | AgentSpec | The versioned part of an agent: instructions, input and output schemas, model settings, skill bundles, MCP connections, environment secrets, artifacts and limits. Replaced whole on edit. | Configuration, settings |
| **Instructions** | instructions | The standing guidance text an agent carries into every run. | System prompt |
| **Input schema, output schema** | inputSchema, outputSchema | JSON Schemas: what a run's data must satisfy, and what its result must satisfy. Output is required. | Contract |
| **Limits** | AgentLimits | `maxSteps` and `timeoutMinutes` for one run. | Budget |
| **Environment secret** | EnvironmentSecret | A project secret key set as an environment variable for the agent's tools, pinned to a secret version. | Env var, credential binding |
| **Artifact requirement** | AgentArtifactRequirement | One file the agent must or may publish: name, file name, required, media type. | Output rule |
| **Skill bundle** | SkillBundle | An organisation's versioned set of skills (a SKILL.md, an archive file or a GitHub path) an agent pins by name and version. On screen: Skill. | Plugin, prompt pack |
| **MCP connection** | MCPConnection | An organisation's MCP server: endpoint, transport, authentication (`none`, `headers`, `oauth`). An agent allows some or all of its tools. | Integration, MCP server |
| **MCP authorization** | MCPAuthorization | A project's stored credentials for one MCP connection: headers, or OAuth consent through `connect`. Verified by tool discovery. | Token, login |
| **Secret** | Secret | A project's named, versioned set of key-value pairs. Values are written, never returned; a version shows its key names. | Env, variable |
| **Secret version** | SecretVersion | One immutable numbered set of keys; new data saves a new version. | Revision |

## Sessions and runs

| Term | Spec | Definition | Aliases to avoid |
|------|------|-----------|-----------------|
| **Session** | Session | A conversation with one agent version inside a project, on one compute provider. Holds an ordered series of runs, attachments, metadata and per-session secrets. | Task, chat, thread |
| **Session state** | SessionState | `idle`, `running`, `requires_action` (see required actions), `closed`. Plain string on the wire; more may come. | Session status |
| **Required action** | SessionRequiredAction | What must happen before the session can go on. Today `input_request`: the agent asked questions, answered with a reply run. | Prompt |
| **Close** | closeSession | Ending a session for good. New runs are refused with `session_closed`. | Delete, archive |
| **Run** | Run | One input and its outcome inside a session. | Turn, message, job |
| **Run input** | RunInput | Either `data` (valid against the input schema) or a `reply` answering a run's questions, with optional attachments. On screen: Input. | Prompt, payload |
| **Run phase** | RunStatusPhase | `Pending`, `Preparing`, `Running`, `Publishing`, `Completed`, `Failed`, `Cancelled`. | Run status, state |
| **Submission** | RunSubmission | What the agent handed back: a `result` (value valid against the output schema), `needsInput` (questions) or `unableToComplete` (a reason). | Answer, response |
| **Cancel** | cancelRun | Asking a run to stop; accepted (202) before it has stopped. | Abort, kill |
| **Checkpoint** | RunCheckpoint, checkpointEnabled | The saved state a later run in the session resumes from. Enabled per session. | Snapshot, continuation state |
| **Artifact** | Artifact | A file a run published, with a phase (`Pending`, `Available`, `Failed`); downloadable once Available. | Output, attachment |
| **File** | File | An immutable uploaded file owned by a project (run attachments) or an organisation (skill bundle archives). | Upload, document |
| **Attachment** | Attachment | A file reference given to a session or a run, with an optional description. | Upload |
| **Usage** | RunUsage, SessionUsage | Tokens, requests and cost measured by the model gateway. A run's usage is `pending`, `recorded` or `unavailable`; a session's sums its recorded runs. | Billing, metrics |

## Live activity

| Term | Spec | Definition | Aliases to avoid |
|------|------|-----------|-----------------|
| **Live activity** | RunEvent stream | The run's events over SSE: session ready, execution started, reasoning, messages, tool started and completed, execution finished. Resumed with `Last-Event-ID`. Ends with `stream.end`. | Logs, transcript |
| **Audit record** | AuditRecord stream | Redacted tool inputs and outputs of a run, over a second SSE stream. | Logs |
| **Connection** | (screen word) | Whether the live activity stream is connected, reconnecting or unavailable. Never a run phase. | Status |

## Relationships

- An **Account** belongs to one or more **Organisations**, each with an **Organisation role**, and to some of their **Projects**, each with a **Project role**.
- An **Organisation** has **Projects**, **Model providers**, **Configured models**, **Compute providers**, **MCP connections**, **Skill bundles** and organisation **Files**.
- A **Project** has **Agents**, its own **Environments**, **Secrets**, **Sessions**, project **Files** and **MCP authorizations**.
- An **Agent version** pins one **Configured model**, one **Environment version**, **Skill bundles** by version and **Secrets** by version.
- A **Session** pins one **Agent version** and one **Compute provider**; it has **Runs**. A **Run** has **Live activity**, **Audit records**, **Artifacts**, a **Checkpoint** and **Usage**.

## Flagged ambiguities

- "Session" is the API's session only. Signing in creates a login session, never called a Session on screen.
- "Version" is explicit in this API for agents, environments, secrets and skill bundles. There are no revisions and no templates.
- "Model": say **Configured model** for what an agent runs on and **Model provider** for the endpoint; `modelId` is the upstream name.
- "Organisation" is spelled with an s everywhere a person reads it, as the API spells it.
