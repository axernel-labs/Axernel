# Supervisor API

`openapi.yaml` defines the backend-facing HTTP contract. Run `make generate-supervisor-api`
from the repository root to regenerate the Go models and client in `apis/supervisor/`.
The generated directory contains no hand-written files.

The generated client handles JSON requests and responses. OpenAPI Generator v6 reads
`text/event-stream` and checkpoint downloads completely before returning, so its
event, audit, and checkpoint methods are not suitable for live streaming or large
bundles. Those transports need a separate streaming client.

## Recovery behavior

- If the sandbox remains but the supervisor or runner dies, keep the workspace
  and Strands session directory and continue the run from its latest usable
  in-progress snapshot. If the original prompt was not saved yet, send that
  prompt again instead of using the runner's `resumeInterrupted` mode. A tool
  call interrupted before its result was saved may execute again.
- If the sandbox is lost, restore the last published checkpoint of the
  workspace and session directory in a replacement sandbox, then apply the
  immutable run input again. Progress made after that checkpoint may be lost.

`running` alone does not prove the current prompt is in a snapshot: the runner
emits `execution.started` before invoking Strands. The supervisor must choose
the runner's internal resume mode from the state actually restored, not infer
it from the run phase. The backend-facing run assignment does not need a
`resumeInterrupted` field.

This is the intended recovery contract. The current Go supervisor has a runner
launcher, stream observer, and initial-run request builder. The builder rejects
unmapped capabilities and runs requiring a recovery decision. The recovery
reconciler and checkpoint handling are still to be built.

## Container image

Build from the repository root:

```sh
docker build -f supervisor/Dockerfile -t axernel-supervisor:local .
```

The image contains `/axernel/bin/supervisor` and the PyInstaller-packaged
`/axernel/bin/strands-runner`. Submission MCP is served by the supervisor;
no separate MCP executable or system Python installation is needed.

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
