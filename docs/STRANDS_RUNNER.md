# Legacy TypeScript Strands runner

This document describes the older TypeScript implementation, not the runner used
by the current supervisor image. For current behavior, read the
[Python runner README](../runners/strands-python/README.md) and
[supervisor README](../supervisor/README.md). The historical submission transport,
packaging, and recovery limitations below do not describe the Python runner.

This package runs **one Axernel task in one child process** using the Strands TypeScript SDK. Its consumer is the Axernel supervisor: the supervisor starts the process, supplies a validated run request, reads its events, and owns the accepted result. A future UI should consume the supervisor's view of those events, not connect to the runner process directly.

The package lives in [`runners/strands`](../runners/strands). The source entry point is [`src/main.ts`](../runners/strands/src/main.ts). The supervisor process launcher is not in this repository yet; [`scripts/live-run.ts`](../runners/strands/scripts/live-run.ts) is a manual test launcher.

## Executable for the sandbox

Run `pnpm build:executable` from the repository root. It uses pinned Bun to produce `runners/strands/dist/axernel-strands-runner` for the build host. Set `AXERNEL_BUILD_TARGET=bun-linux-arm64` or `bun-linux-x64` to cross-build for the sandbox's architecture. The output is one architecture-specific executable containing the Bun runtime, the runner, and its JavaScript dependencies. It needs a compatible Linux C library; it is not a statically linked binary.

Copy **that executable** and the existing Go `agent-runtime` submission MCP executable into the sandbox. Do not copy the TypeScript source, `dist/main.js`, or `node_modules`. The supervisor launches the runner executable with the same stdin, stdout, stderr, and FD 3 contract described below; `submission.runtimeExecutable` names the Go executable. The input and output schemas are unchanged. `pnpm build` and `pnpm start` remain available for the Node development build.

The SDK root export references optional S3, Anthropic, Google, and Cedar integrations that this runner does not configure. The executable build replaces those imports with modules that throw if used. A newly unresolved import fails the build, and adding one of these integrations requires updating the package and its integration checks.

## Process boundary

| Channel           | Direction                   | Content                                                                                                                    |
| ----------------- | --------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| stdin             | Supervisor → runner         | One UTF-8 JSON `RunRequest`, then EOF. Maximum 2 MiB.                                                                      |
| stdout            | Runner → supervisor         | One JSON object per line: progress events followed by exactly one `execution.finished` event when output remains writable. |
| file descriptor 3 | Runner → supervisor         | Separate JSON-lines audit stream of tool inputs and outputs. The launcher must provide and drain this descriptor.          |
| stderr            | Runner → operator           | Process diagnostics, not part of either protocol.                                                                          |
| local HTTP        | Submission MCP → supervisor | The actual result, question, or unable-to-complete submission and the supervisor's acceptance feedback.                    |

The supervisor supplies a new `runId` for each execution. A `sessionId` identifies a conversation that may span runs. There is no separate `executionId` in this contract.

## Input: `RunRequest`

[`src/protocol/request.ts`](../runners/strands/src/protocol/request.ts) is the strict runtime schema. Unknown fields are rejected. This is an illustrative fresh request; paths and addresses must be supplied by the supervisor:

```json
{
  "protocolVersion": 2,
  "runId": "run-123",
  "sessionDirectory": "/state/sessions",
  "workingDirectory": "/workspace",
  "secretEnvironmentVariables": ["GH_TOKEN"],
  "configuration": {
    "instructions": "Complete the task and submit the result.",
    "outputSchema": {
      "type": "object",
      "properties": { "summary": { "type": "string" } },
      "required": ["summary"]
    },
    "mcpServers": {
      "github": {
        "transport": "streamable-http",
        "url": "http://127.0.0.1:8080/mcp",
        "headers": { "x-bf-vk": "${BIFROST_MCP_KEY}" }
      }
    }
  },
  "submission": {
    "runtimeExecutable": "/opt/axernel/agent-runtime",
    "supervisorUrl": "http://127.0.0.1:8081"
  },
  "artifacts": {
    "directory": "/state/artifacts/run-123",
    "requirements": [
      { "name": "report", "fileName": "report.md", "mediaType": "text/markdown", "required": true }
    ]
  },
  "input": { "data": { "task": "Write a short report." } },
  "model": {
    "baseUrl": "http://127.0.0.1:8080/v1",
    "modelId": "openrouter/deepseek/deepseek-v4.1-flash",
    "apiKeyEnvironmentVariable": "BIFROST_MODEL_KEY",
    "maxOutputTokens": 8192
  },
  "limits": { "maxSteps": 30 }
}
```

| Field                                    | Meaning                                                                                                                                                                                                                                                                                                                         |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `protocolVersion`                        | Must be `2`.                                                                                                                                                                                                                                                                                                                    |
| `runId`                                  | Supervisor-generated identifier for this run and its submission URL.                                                                                                                                                                                                                                                            |
| `sessionDirectory`, optional `sessionId` | Persistent storage root. Omit `sessionId` for a fresh session; provide it to resume a saved session. A new run in an existing conversation provides the existing ID.                                                                                                                                                            |
| `workingDirectory`                       | Directory in which the agent and its shell tools work.                                                                                                                                                                                                                                                                          |
| `secretEnvironmentVariables`             | Names of additional tool credentials already present in the child environment; use `[]` when there are none. Model and MCP credential names are inferred separately.                                                                                                                                                            |
| `configuration`                          | Agent instructions, application result schema, optional selected skill directories, and optional MCP servers. External MCP supports Streamable HTTP, SSE, or stdio. The `submission` MCP name is reserved.                                                                                                                          |
| `submission`                             | Local Go `agent-runtime` executable and supervisor base URL. The model does not receive or construct the run-scoped submission URL.                                                                                                                                                                                             |
| `artifacts`                              | Writable destination and declared filenames. Requirement names and destination filenames must each be unique.                                                                                                                                                                                                                   |
| `input`                                  | Either `{ "data": <JSON value> }` or `{ "reply": { "toRunId": "...", "answers": [{ "questionId": "...", "value": "..." }] } }`. A reply requires `sessionId`. Either form may include `sessionAttachments` and `runAttachments` metadata (`name`, absolute `path`, `mediaType`, `sizeBytes`, `sha256`, optional `description`). |
| `model`                                  | OpenAI-compatible gateway endpoint, model ID, credential environment-variable name, and optional per-model-call `maxOutputTokens`.                                                                                                                                                                                              |
| `limits.maxSteps`                        | Positive Strands agent turn limit. There is no aggregate token limit or runner-owned wall-clock limit.                                                                                                                                                                                                                          |

The runner validates the request shape and reads attachment metadata, but does not open or verify attachment files. `configuration.outputSchema` is carried in the request; the **supervisor's submission endpoint** is authoritative for validating the submitted value, so those schemas must agree.

To enable skills, supply `configuration.skills` as an array of absolute paths to individual skill directories already staged in the sandbox, for example `"skills": ["/opt/axernel/skills/review"]`. Each directory must contain a valid `SKILL.md`; references, scripts, and assets may live below it. The runner loads only the listed directories and rejects missing skills, duplicate skill names, and symbolic links. It records a content hash of each selected directory in the session manifest. A resumed run must provide the same skill names and content, though the directories may be at different absolute paths. Skills provide instructions and files, not additional tool permissions. Plugin-package manifests and automatic skill discovery are not supported yet.

## What happens during a run

1. The runner decodes stdin, changes to `workingDirectory`, validates selected skills, and creates or resumes the native Strands session in `sessionDirectory/<sessionId>`. Fresh runs generate the session ID. Explicit resume fails if its saved manifest or snapshot is missing, incomplete, corrupt, version-incompatible, or names different skill content. See [`src/session.ts`](../runners/strands/src/session.ts).
2. It connects the built-in submission MCP first, then configured MCP servers. The submission process runs as `agent-runtime submit <supervisorUrl> <runId>` and exposes exactly one trusted tool, `submission_submit_response`. See [`src/mcp.ts`](../runners/strands/src/mcp.ts).
3. It builds the Strands agent with shell/read/write/edit tools, todos/environment plugins, selected skills, sequential tool execution, and the configured model. The agent can activate a selected skill through Strands' `skills` tool. It prompts the agent with the task and artifact requirements. See [`src/agent-config.ts`](../runners/strands/src/agent-config.ts).
4. It observes completed assistant messages and tool start/completion events. Executed tool inputs and outputs also go to the audit stream. See [`src/events.ts`](../runners/strands/src/events.ts).
5. The agent calls `submission_submit_response`. The Go MCP process sends that submission to the run-scoped supervisor endpoint. The supervisor validates the result and required artifacts and returns acceptance or rejection. On rejection, the **same live agent** can fix the result or files and submit again. The runner completes only after accepted feedback; missing, exhausted, or untrustworthy feedback becomes a failure. See [`src/submission.ts`](../runners/strands/src/submission.ts).
6. After acceptance, the runner saves the native session snapshot and emits `execution.finished`. The supervisor retains the submitted value and decides how to publish artifacts. The terminal event is a status report, not a copy of the submitted result.

Only a completed prior session can currently be resumed. A crash or failed run may leave an `in_progress` manifest, which explicit resume rejects; this is not crash-checkpoint recovery.

## Output: progress and terminal events

Each stdout line has `protocolVersion: 2`, `runId`, a sequence number starting at 1, an ISO timestamp, and one event-specific payload. The [event schema](../runners/strands/src/protocol/events.ts) defines these six types:

| Event                | Payload                                                                             |
| -------------------- | ----------------------------------------------------------------------------------- |
| `session.ready`      | `sessionId`, `mode: fresh \| resumed`                                               |
| `execution.started`  | No additional fields.                                                               |
| `assistant.message`  | Completed assistant `text`, `truncated`. No word-by-word deltas or reasoning event. |
| `tool.started`       | `toolCallId`, `toolName`.                                                           |
| `tool.completed`     | `toolCallId`, `toolName`, `status: succeeded \| failed`. Tool content is on FD 3.   |
| `execution.finished` | Terminal `status`, `sessionId`, and an error or reason when applicable.             |

Terminal statuses are `completed`, `needs_input`, `unable_to_complete`, `failed`, and `cancelled`. The first three correspond to **accepted application submissions** and exit 0. `failed` is a runner/infrastructure failure and exits 1 (invalid requests exit 2); cancellation exits 130. `needs_input` questions and `unable_to_complete` reasons are in the supervisor's accepted submission, not duplicated in the terminal event. A failed event includes a typed error code such as `SESSION_NOT_FOUND`, `STEP_LIMIT_REACHED`, `SUBMISSION_REJECTED`, `MODEL_FAILED`, or `OUTPUT_FAILED`.

The normal event stream does not include tool arguments/results, model reasoning, token usage, or the final submitted JSON value.

## Audit stream and secrets

FD 3 emits independently sequenced [`auditVersion: 1` records](../runners/strands/src/protocol/audit.ts): `tool.input` and `tool.output`. Both carry `runId`, `toolCallId`, `toolName`, timestamp, and `{ text, truncated }`; output also has `status`. The text contains sanitized JSON for tool arguments or tool results. Text is capped at 64 KiB; binary media contributes metadata, not bytes. Correlate audit and stdout tool events with `runId` and `toolCallId`, not their independent sequence numbers.

The runner replaces the **exact values** of known model, MCP, and declared environment secrets with `[REDACTED]` in assistant text and audit payloads. It removes model/MCP credentials from the process environment after connecting; declared tool secrets remain available to shell children. This redaction does not prevent transformed-secret leaks or deliberate network exfiltration. The supervisor must restrict access to retained audit data and drain FD 3 while the runner is active. A broken audit channel fails the run.

## Ownership and verification

The runner owns agent execution, native session persistence, event projection, and its connection to the submission MCP. The supervisor owns run IDs, session and artifact storage placement, deadlines, submission attempts/validation, accepted values, artifact publication, and any UI-facing history. The manual `live:run` script saves FD 3 to a mode-0600 file and checks record pairing, run ID, sequence, and absence of the two Bifrost key values; production supervision still needs its own consumer.

Run `pnpm install --frozen-lockfile`, `pnpm check`, `pnpm build`, and `pnpm test` from the repository root. The process tests build and execute the Bun artifact with the Go submission MCP; they cover artifact rejection and repair, resume in another process, missing state, failed audit output, and cancellation. A live Bifrost run in Docker called GitHub `issue_read` through the MCP gateway, submitted a result, and produced paired audit records without runner source files or `node_modules` visible to the container.
