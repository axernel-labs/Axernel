# Runner protocol

The supervisor starts one runner process per execution attempt. The runner
executes the task, reports progress and submits its response to the supervisor.

## Communication

| Channel | Purpose |
|---|---|
| Standard input | Execution request |
| Standard output | Execution events |
| Standard error | Diagnostics |
| File descriptor 3 | Tool audit records |
| Environment variables | Credentials |
| Submission MCP | Response submission and validation |
| Filesystem | Workspace, session state and artifacts |

## Execution request

The supervisor writes one newline-terminated JSON request to standard input and
closes the pipe.

The request uses protocol version 2 and includes the run ID, attempt number,
agent configuration, model configuration, input, execution limits and filesystem
paths.

The supervisor passes the step budget in `limits.maxSteps` and the absolute
deadline in `limits.deadlineAt` (RFC 3339). The supervisor enforces the deadline
across attempts. A runner may use it to report the remaining time.

Set `AXERNEL_REASONING_EFFORT` on the supervisor to pass `model.reasoningEffort`
to a compatible provider. Leave it unset to use the provider default. Both
extensions to v2 are optional. Deploy the bundled supervisor and runner together
because older runners may reject unknown fields.

Credentials are supplied through environment variables. The request references
them by name. For each entry in `secretEnvironmentVariables`, the supervisor
passes the value as `AXERNEL_TOOL_SECRET_<name>`. This prevents the interpreter
from treating a tool setting as a startup option. The runner exposes the
original name to tools after startup. Both bundled runners also accept the
original variable name from older supervisors.

## Execution events

The runner writes one JSON object per line to standard output. Each event
includes the protocol version, run ID, attempt number, sequence number and
timestamp.

Sequence numbers start at 1 for each attempt.

| Event | Description |
|---|---|
| `session.ready` | The runner created or restored a session. |
| `execution.started` | The runner saved the input or resumed an interrupted execution. |
| `assistant.message` | The model produced a message. |
| `assistant.reasoning` | The model returned readable reasoning text. |
| `tool.started` | A tool invocation started. |
| `tool.completed` | A tool invocation succeeded or failed. |
| `execution.finished` | Execution ended. |

Standard output is reserved for protocol events. Write diagnostics to standard
error.

## Tool audit

The runner writes audit records to file descriptor 3 using audit protocol
version 1.

Each tool invocation produces a `tool.input` record and a `tool.output` record.
Both records identify the tool and the tool call.

Audit records have their own sequence numbers. Payloads must be bounded and
redacted. The `truncated` field indicates whether content was omitted.

## Submission

The supervisor exposes a `submit_response` tool over Streamable HTTP MCP at
`submission.url`. The endpoint is scoped to the run and execution attempt.

The runner supports three submission outcomes.

| Outcome | Required content |
|---|---|
| `result` | A value conforming to the output schema and any required artifacts. |
| `needs_input` | Questions for the user. |
| `unable_to_complete` | A reason the task could not be completed. |

The supervisor validates each submission. If validation fails, the runner
returns the errors to the agent so it can correct the submission within the
remaining execution limits.

After acceptance, the runner stops executing tools, saves its session, emits
`execution.finished` and exits.

A successful process exit alone does not establish task completion. The
supervisor requires an accepted submission.

## Session recovery

The runner stores its session under `sessionDirectory`.

A follow-up run restores the session and appends the new input. When
`resumeInterrupted` is set, the runner continues the interrupted execution
without appending the input again.

If the requested session cannot be restored, the runner reports a failure.

## Artifacts

The runner writes declared artifacts under `artifacts.directory`. Each run has
its own artifact directory.

The supervisor validates required artifacts before accepting a result.

## Cancellation

The supervisor stops the runner's process group when a run is cancelled or
exceeds its deadline.

Processes that detach from the group may survive cancellation.
