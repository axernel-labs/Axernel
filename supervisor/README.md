# Supervisor API

`openapi.yaml` defines the backend-facing HTTP contract. Run `make generate-supervisor-api`
from the repository root. Make installs the pinned Mage binary into `bin/` if needed,
then calls `bin/mage generate:supervisorAPI` to regenerate the Go models and client in
`apis/supervisor/`. `CONTAINER_RUNTIME` selects the container CLI and defaults to `docker`.
The generated directory contains no hand-written files.

The generated client handles JSON requests and responses. OpenAPI Generator v6 reads
`text/event-stream` and checkpoint downloads completely before returning, so its
event, audit, and checkpoint methods are not suitable for live streaming or large
bundles. Those transports need a separate streaming client.

## HTTP and MCP

Backend REST endpoints require `Authorization: Bearer <AXERNEL_SUPERVISOR_TOKEN>`.
`GET /internal/v1/health` checks SQLite connectivity; an active run remains healthy.
`GET /internal/v1/status` reports `ready` or `busy`, with `activeRunId` when busy.
The backend must submit at most one unfinished run at a time.

The submission surfaces are served without the backend token on a separate
loopback listener (`--runner-listen-address`, default `127.0.0.1:8081`), so only
processes inside the sandbox can reach them. They are not served on `--listen-address`:

- `GET /internal/v1/runs/{runId}/submissions` reads the current output contract and
  accepted submission, including after completion.
- `POST /internal/v1/runs/{runId}/submissions` accepts candidates with the current
  `X-Axernel-Run-Attempt` header.
- `/internal/v1/runs/{runId}/attempts/{runAttempt}/mcp` serves Streamable HTTP MCP.
  The supervisor constructs this URL for the runner's `submission.url`; the model
  supplies only the candidate outcome. This is an MCP transport, not a REST operation
  in `openapi.yaml`.

Submission writes check the attempt number and return an existing accepted outcome
on repeat calls, even after completion. If no accepted outcome exists and the current
attempt has Completed=True, new candidates are rejected without consuming a submission
attempt. REST returns HTTP 409; the MCP tool returns an error result.

## Completion and streams

Conditions carry `observedRunAttempt`; consumers must match it to `status.runAttempt`.

- `ExecutionStarted=True`: the current input has been saved, or interrupted execution
  has restored its saved snapshot.
- `ExecutionCompleted=True`: the runner stopped and its accepted submission was
  verified (`result`, `needs_input`, or `unable_to_complete`).
- `CheckpointReady=True`: the workspace and session archive has been captured.
- `Completed=True`: supervisor processing is finished. Failed and interrupted runs
  can complete processing without an accepted outcome or checkpoint.

The authenticated `/events` and `/audit` endpoints replay saved records, then follow
new ones. SSE IDs are database cursors, separate for each stream; `Last-Event-ID`
overrides `after`. Runner restarts retain these cursors in the same database. They
are not portable across replacement sandboxes.

Streams drain and send `stream.end` after current-attempt `ExecutionCompleted=True`,
or `Completed=True` for terminal failure/interruption. They do not wait for
checkpointing. Capture/streaming failures send `stream.error` with an `APIError`.
Use `GET /runs/{runId}` under `/internal/v1` to observe checkpointing and final status.

See the [runner protocol](RUNNER_PROTOCOL.md) for execution requests,
events, submissions and session recovery.

## Recovery and checkpoints

If the sandbox remains, unfinished runs can recover using the workspace, runner
session snapshots, and supervisor SQLite records. When execution was acknowledged,
the supervisor sets the runner's internal `resumeInterrupted` flag and invokes it
without adding the task again. Otherwise it sends the original input. A tool call
without a saved result may execute again. Missing or unusable resume state fails
explicitly. The backend-facing assignment has no `resumeInterrupted` field.

After supervisor restart, credentials must be supplied again by repeating the same
assignment when `AwaitingCredentials=True`. Repeating an assignment refreshes
credentials and returns the existing run; it does not reopen `Completed=True` runs,
including terminal interrupted runs. New assignments return HTTP 202; existing
assignments return HTTP 200. Different specifications for the same ID conflict.

Every assignment must specify `captureCheckpointArchive`. When true, the supervisor
archives `workspace/` and `sessions/` after the runner exits with an accepted outcome.
The archive excludes SQLite and its event and audit records. The supervisor retries
failed captures without rerunning the agent. Once `CheckpointReady=True`, the backend
can download the archive from `/internal/v1/runs/{runId}/checkpoint`.

When false, the supervisor completes processing without creating an archive or
setting `CheckpointReady`. The supervisor behaves the same whether checkpointing is
disabled or the backend takes a provider snapshot after successful completion.

If the sandbox is lost, restore the last retained checkpoint before starting the
replacement supervisor, then apply the run input again. Progress after that recovery
point may be lost. A checkpoint filename is scoped to its run ID.

Runner exit does not prove that every descendant tool process has stopped. Stronger
process-tree recovery remains deferred; do not treat run conditions as that guarantee.

## Container image

The default sandbox image includes the [Pi](../runners/pi-typescript/README.md)
and [Strands](../runners/strands-python/README.md) runners. Use the `pi` or
`strands` build target to include a single runner.

Run the following commands from the repository root.

```sh
docker build -f images/sandbox/Dockerfile -t axernel-supervisor:local .
docker build -f images/sandbox/Dockerfile --target pi -t axernel-supervisor:pi .
docker build -f images/sandbox/Dockerfile --target strands -t axernel-supervisor:strands .
```

The supervisor starts the runner specified by the assigned agent version.
The combined image provides `/axernel/bin/pi-runner` and
`/axernel/bin/strands-runner`. A run fails with `INITIALIZATION_FAILED`
if the selected runner is unavailable.

The supervisor serves the submission tool over Streamable HTTP.

Set `AXERNEL_SUPERVISOR_TOKEN` in your shell, then start the image:

```sh
docker run --rm --name axernel-supervisor \
  -p 127.0.0.1:8080:8080 \
  -e AXERNEL_SUPERVISOR_TOKEN \
  -v axernel-state:/axernel/state \
  -v axernel-workspace:/workspace \
  axernel-supervisor:local
```

The default command starts `supervisor serve` on port 8080, with the workspace
at `/workspace`, artifacts at `/workspace/artifacts`, and SQLite and sessions
under `/axernel/state`. Build the image for the target OS/CPU architecture.
