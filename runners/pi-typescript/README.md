# Pi runner

The Pi runner executes one Axernel run attempt using the Pi SDK. The supervisor
starts the process and validates its submission. See the [runner protocol](../../supervisor/RUNNER_PROTOCOL.md)
for the request, event and audit formats.

## Build and test

Use Node.js 22.19 or later and the pnpm version in `package.json`.

```sh
corepack pnpm install --frozen-lockfile --ignore-scripts
corepack pnpm test
```

Build the sandbox from the repository root and run the supervisor integration
tests against the resulting image.

```sh
docker build -f images/sandbox/Dockerfile --target pi -t axernel-supervisor:pi .
AXERNEL_TEST_IMAGE=axernel-supervisor:pi CONTAINER_RUNTIME=docker \
  go test -tags=integration -count=1 -timeout=20m ./supervisor/integration
```

Select the image in the agent's environment. Pin the image digest before
deploying it. Keep that environment version available for existing sessions.
Pi and Strands use different session formats.

## Execution

[runner.ts](src/runner.ts) calls Pi's agent loop with the tools configured for
the run. Only the supervisor's submission endpoint can accept a result.
Tool calls execute in order. Once the supervisor accepts a submission, the
runner blocks subsequent calls in the same model response.

[model.ts](src/model.ts) sends OpenAI-compatible chat requests through the
assigned gateway. Each model call counts as one step, even if the runner
restarts before the call finishes. Pi retries transient provider errors up
to twice before streaming begins. These HTTP retries share the original
step. The supervisor enforces the deadline.
The runner adds the remaining time and call budget to the current request
without saving them in the conversation.

The shell uses Pi's `createLocalBashOperations` to run commands in the
workspace. Set `background` to return a job ID if a
command runs for more than five seconds. Use `shell_job` to collect new output
or stop a job. Up to three background jobs may be outstanding. The default
timeout is 120 seconds. Collect each job's final output or stop it before
submitting. If any job remains outstanding, the runner returns its ID to the
agent and withholds the submission from the supervisor. This includes jobs
that have finished but whose output is still waiting for collection.
Each shell command runs in a separate process group. A command timeout or
explicit stop terminates the group. Job IDs expire when the attempt ends.

## Sessions

[session.ts](src/session.ts) records the run ID and input before acknowledging
execution. The runner writes a single history. Each entry after the first must
refer to the preceding entry as its parent.

On restart, the runner checks the saved input and tool results. Each result
must match a call in the same turn by ID and tool name. A later turn can
reuse the ID.

If the last turn contains calls without results, the runner records an
interruption for each outstanding call and resumes the conversation. The
model can then check whether the operation completed. The same guidance
applies when an MCP response is lost during execution. The runner never
repeats a call automatically.

The supervisor handles submissions separately. Only an explicit acceptance
completes the run.

Tool calls in a single model response share a text preview allowance. The
runner subtracts the estimated size of the system prompt and tool definitions
from the context window, then allocates one byte per remaining token. Two
calls with 10,000 tokens remaining each receive up to 5,000 bytes of preview.
The per-result limit is 20 KiB.

For longer results, [tools.ts](src/tools.ts) uses Pi's
[truncation utilities](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md#output-truncation)
to show the beginning and end. The model can read the full redacted text from
the session's `context` directory. A failed write adds a warning to the
preview and preserves the tool's original status.

[ShellOutput](src/shell-output.ts) collects redacted stdout and stderr.
Once output exceeds 20 KiB, it writes the full log to the session directory
and keeps the beginning and end in memory. Each `shell_job` poll returns
only the output since the previous poll. Large logs count toward the
session's disk usage and checkpoint size.

## Context management

[context.ts](src/context.ts) uses the provider's token count for the previous
response and estimates the tokens added by subsequent tool results. On startup,
after compaction or when usage is unavailable, Pi estimates the entire request,
including the system prompt and tool definitions.

The runner reserves a quarter of the window for the reply. A larger configured
output limit increases this reserve up to half the window. The runner caps an
explicit output limit at the estimated space remaining. Pi keeps recent tool
calls with their results when it compacts older messages.

[model.ts](src/model.ts) asks the same model to update the previous summary
with the messages removed from context. Each summary counts as one model call.
Its output limit is the smallest of 2,048 tokens, one eighth of the context
window and the model's output limit. The last available call is reserved for
the agent. If a summary fails or is skipped, the runner keeps an excerpt of
the previous summary when available. The original transcript remains on disk.

If the provider rejects a request for exceeding its context window, the runner
compacts older history and retries the model request once. The retry uses saved
tool results. The rejected request, any summary and the retry each count toward
the step limit. Recovery stops if the budget is exhausted, no history can be
removed or the retry also exceeds the window.

The runner checks the estimated input size again after compaction. If there
is no space for a reply, the run stops before sending the request. Provider
token counts can differ from the estimate.

## Limitations

- The runner supports Streamable HTTP MCP. Stdio and legacy SSE transports are
  unsupported.
- If the runner crashes or the supervisor forcibly terminates it, shell
  processes may continue running and writing to the workspace.
- A replacement sandbox needs a retained checkpoint. If the first run failed
  before saving one and the sandbox was lost, start a new session.
