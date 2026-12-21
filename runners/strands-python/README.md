# Axernel Strands runner (Python)

This directory contains the Python port of Axernel's Strands runner. The **supervisor** starts one runner process per run. The runner executes the task with Strands and the configured model/MCP gateway. The Go supervisor serves the run-scoped `submission_submit_response` tool over Streamable HTTP MCP and validates each submitted outcome and its required artifacts. No separate submission MCP executable is needed.

## Process contract

The supervisor writes one protocol-v2 JSON request to stdin. Required fields are `runId`, `runAttempt`, `sessionDirectory`, `workingDirectory`, `configuration` (instructions, result JSON schema, selected skills, external MCP servers), `submission` (`url` pointing to the run/attempt-scoped Streamable HTTP MCP endpoint), `artifacts` (directory and named requirements), `input` (task data or a reply), `model` (OpenAI-compatible endpoint, model ID, credential environment variable, and `contextWindowLimit`), `limits.maxSteps`, and `secretEnvironmentVariables`. Optional `configuration.environmentTools` lists curated commands installed in the sandbox image as `{name, description}` entries; the runner includes these descriptions in the agent's instructions, including when resuming an interrupted run. Credential values are never included in that list. The backend supplies the selected model's context capacity in `model.contextWindowLimit`; the runner passes it to Strands for context-utilization estimates. It is not a per-run token budget. The complete validated shape is in [protocol.py](src/axernel_strands_runner/protocol.py). An omitted `sessionId` creates a fresh session; an explicit `sessionId` requires an existing Strands snapshot and fails if it is missing or cannot be restored. A new run in an existing conversation supplies that conversation's `sessionId`.

The runner writes newline-delimited JSON **events** to stdout: `session.ready`, `execution.started`, completed `assistant.reasoning` and `assistant.message`, `tool.started`, `tool.completed`, and one `execution.finished`. Reasoning is emitted only when the model returns readable reasoning text; provider-redacted reasoning and signatures are never exposed. Both assistant event types carry redacted, bounded `text` and a `truncated` flag. The final status is `completed`, `needs_input`, `unable_to_complete`, `failed`, or `cancelled`. `failed` includes a typed runner error such as `STEP_LIMIT_REACHED` or `SESSION_NOT_FOUND`; the other three task outcomes require an accepted submission from the Go MCP. Tool inputs/results are written as a separate, redacted JSON-line **audit stream** on file descriptor 3. stderr is diagnostic only. The runner emits no token deltas.

The model calls `submission_submit_response` with `result` (value matching the request's JSON schema), `needs_input` (questions), or `unable_to_complete` (reason). A rejection is returned to the still-running agent, so it can repair a value or artifact and submit again. Sequential tool execution keeps writes before submission. Strands saves the latest session snapshot after each message, including during an invocation; the runner also saves after an accepted submission. A restored snapshot may end with an unfinished tool call, which Strands can run again. The session directory is sensitive state and must be retained with the task workspace to resume. Selected skills are loaded from their `SKILL.md` directories. TypeScript runner snapshots are a different native format and cannot be resumed by this port.

Future work: evaluate whether a proposed `result`, `needs_input`, or `unable_to_complete` is the best justified outcome for the task before accepting it. Shape validation alone cannot make that judgment: a valid `summary` can still describe why the requested deliverable was impossible. The supervisor remains deterministic, and this model-based evaluation must not run inside the runner. An evaluator on the submission path should return actionable rejection feedback while the agent is still running; an approved candidate can then reach the supervisor. Before implementation, decide how the evaluator obtains trustworthy task and tool evidence, where rejected attempts are recorded and bounded, and which process owns the evaluation call.

`runAttempt` is a required positive integer assigned by the supervisor for this sandbox. Every event and audit record echoes it; the runner never increments it. Event sequence numbers restart at 1 for each invocation.

For interrupted execution of an unfinished run, the supervisor constructs another runner request with the same `runId` and `input`, allocates the next `runAttempt`, adds the saved `sessionId`, and sets `resumeInterrupted: true` when execution was previously acknowledged. The backend does not set this runner-internal flag. Without acknowledgment, the supervisor sends the original task input again. The runner restores the snapshot and invokes Strands without a new prompt, so the original task is not appended twice. A new run in that session uses a new `runId` and its new input as a normal prompt; `sessionId` alone does not distinguish these cases. The backend does not compose a synthetic “continue” task. An unfinished tool call may execute again. An explicit retry fails if its saved snapshot is missing or corrupt.

`maxSteps` is a Strands model-turn limit. The agent receives a temporary reminder when three or fewer turns remain. Credentials for model and external MCP connections are resolved before those environment variables are removed from the agent's tool environment. Declared tool secrets remain available to tools, and exact known secret values are redacted from event/audit output. This redaction does not provide network isolation.

## Build and verify

From `runners/strands-python`:

```sh
uv sync
uv run pytest -q
uv run mypy
uv run ruff check .
uv run ruff format --check .
uv build
```

The runner-only Docker image contains `/opt/axernel/strands-runner` and expects
an external Streamable HTTP submission MCP endpoint:

```sh
docker build -t axernel-strands-python:local .
```

For the complete sandbox, build from the repository root:

```sh
docker build -f images/sandbox/Dockerfile -t axernel-supervisor:local .
```

That image contains `/axernel/bin/supervisor` and `/axernel/bin/strands-runner`,
without the Python source tree. See the [supervisor README](../../supervisor/README.md)
for startup, authentication, recovery, checkpointing, and SSE consumption.

`scripts/verify-container.py` is a legacy verifier for the former stdio submission
MCP contract. It still supplies `runtimeExecutable` and `supervisorUrl`, which the
current request schema does not accept; it needs migration before reuse.
