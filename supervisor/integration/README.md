# Supervisor integration tests

Ginkgo runs the real supervisor image with a fresh container, temporary workspace
and state storage, a random localhost port, and a generated supervisor token per test.
The tests cover authenticated health and idle status, plus a successful task with a
supervisor-verified artifact and a needs-input outcome with an accepted question. Model responses come from Tokenless; no external model
provider or real credentials are used.

Each task test starts its own Tokenless HTTP server from a scenario YAML file.
The real Python runner reaches it through `host.docker.internal`; the suite adds
Docker's host-gateway mapping. Tokenless listens on an ephemeral host port beyond
loopback, so host firewall rules must allow container access. The test process and
container runtime must run on the same machine.

`scenarios/result.yaml` scripts a file write followed by result submission.
It selects the scenario by model ID and checks the task text through a request
expectation. Prompt matching uses `.*` because Tokenless skips user messages
containing the environment reminders that Strands appends to the task. The
runner executes both tools, and the supervisor validates and persists the result.
The test checks current-attempt completion, the accepted summary, verified artifact
metadata, and Tokenless request expectations. The needs-input test checks the exact
question, a saved session ID, and completion without failure. These scripted tests
verify execution and submission plumbing, not model judgment. Checkpointing is enabled
only in the checkpoint tests.

From the repository root:

```sh
make test-supervisor-integration
```

Mage uses `mg.CtxDeps` to run `build:supervisor` before `test:supervisorIntegration`. It builds
`axernel-supervisor:integration`, then supplies `AXERNEL_TEST_IMAGE` to the suite.
Set `CONTAINER_RUNTIME` to the container CLI executable; it defaults to `docker`
and is used for build, run, port lookup, logs, and removal. The runtime must be running. Build failure stops the target before tests run;
The runtime reuses cached image layers on subsequent runs. The `integration` build tag
keeps Docker tests out of ordinary `go test ./...`, and `-count=1` disables cached
test results.

For example:

```sh
CONTAINER_RUNTIME=docker make test-supervisor-integration
```

The runtime must accept Docker-compatible CLI arguments. Podman has not yet been
verified with this suite.

Make bootstraps `bin/mage` using the version pinned in `go.mod`; no global Mage
installation is needed. To use Mage directly, run `make mage`, then
`bin/mage test:supervisorIntegration`.

To rerun the suite against an already-built image and save a report, including container logs:

```sh
AXERNEL_TEST_IMAGE=axernel-supervisor:integration \
  go test -tags=integration -count=1 -timeout=5m ./supervisor/integration \
  -ginkgo.v -ginkgo.json-report=/tmp/axernel-integration-report.json
```

Cleanup is registered before startup. Logs are attached to the Ginkgo report before
removing the container, including when a test fails. The temporary container storage
is discarded; unrelated containers are left alone.

- `integration_suite_test.go`: Ginkgo entry point and explicit image setting.
- `sandbox_helpers_test.go`: Docker lifecycle, restored-sandbox startup, and typed
  supervisor API calls.
- `model_helpers_test.go`: scenario startup, Tokenless cleanup and failure diagnostics,
  and the container-accessible model URL.
- `skills_helpers_test.go`: packages the plain-text skill fixture into a temporary ZIP
  and checks successful file reads using only the current run's audit stream.
- `fixtures/skills/review/`: readable `SKILL.md` and supporting checklist; no binary
  archive is committed.
- `stream_helpers_test.go`: collects typed records from `supervisor/sdk`. The
  stream test checks UI events, audit inputs/results, increasing cursors, and exact
  replay after `Last-Event-ID`. The SDK handles SSE framing and JSON decoding.
- `checkpoint_helpers_test.go`: reads regular files from downloaded archives without
  extracting them. The checkpoint test reuses `result.yaml` and checks current-attempt
  completion conditions, authentication, download size, and artifact contents.
- `scenarios/checkpoint_restore.yaml`: saves a conversation and workspace, then
  continues in a replacement sandbox restored from the downloaded checkpoint.
  The test destroys the original container and verifies that the replacement has
  no previous run database. Model expectations check restored conversation history,
  reading the saved notes, and writing and reading back the updated notes. The
  sandbox helper extracts the archive before starting the replacement supervisor.
  Two prompt-matched scenarios account for Strands removing its environment reminder
  after the first model request of the resumed run.
- `scenarios/checkpoint_replay.yaml`: publishes a checkpoint, then starts a second
  task that overwrites and reads back the notes before stalling. The test destroys
  that sandbox, restores the earlier checkpoint, and resubmits the exact assignment
  and run ID. It verifies that the original notes are restored, the task input occurs
  once in the replay's initial conversation, and uncheckpointed tool history is absent.
  The replay completes with attempt 1 because attempt counts are sandbox-local.
- `scenarios/skills_restore.yaml`: verifies skill advertisement and file reads before
  and after checkpoint restoration. The replacement receives no source archive but
  retains the same skill selection. Per-run audit checks prove fresh reads rather
  than matching old tool results from restored conversation history.
- `scenarios/result.yaml`: file write and result submission.
- `scenarios/needs_input.yaml`: submission of a question for missing caller input.
- `scenarios/unable_to_complete.yaml`: accepted inability to complete the task,
  with the exact reason preserved and no infrastructure failure.
- `scenarios/needs_input_reply.yaml`: two runs sharing a session; the second request
  must contain the original task, saved question tool call, and caller answer.
  Strands saves a blank assistant message after acceptance, so Tokenless selects
  turn 2 on restoration. Turn 1 rejects unexpected model requests.
- `scenarios/step_limit.yaml`: five shell inspection calls without a submission;
  verifies terminal `STEP_LIMIT_REACHED` on attempt 1. Git commands check availability
  because the test workspace is empty and the image does not include Git.
- `scenarios/runner_recovery.yaml`: stalls the first model request while the test
  sends SIGKILL to the runner's Python process. The supervisor starts attempt 2
  with the same session, restores the task without duplicating the prompt, and
  accepts its result. The supervisor and container remain alive throughout.
- `scenarios/artifact_repair.yaml`: rejects a result with a missing required
  artifact, checks the feedback, writes the file, and resubmits successfully.
  Uses ten steps to avoid budget-warning messages changing Tokenless turn selection.
- `scenarios/deadline.yaml`: keeps the model request stalled until the supervisor
  enforces a twenty-second deadline. Verifies terminal `DEADLINE_EXCEEDED` without
  retry and that the supervisor becomes ready again.
- `run_helpers_test.go`: assignment builders, completion polling, and assertions
  that a condition is true for the current run attempt.
- `run_test.go`: behavior tests with explicit setup, actions, and outcomes. The missing-attachment
  test checks terminal preparation failure on attempt 1, no execution/session or
  submission, and zero model requests. It reuses `result.yaml` only to detect
  unexpected model traffic.

SDK unit tests live in `supervisor/sdk/client_test.go` and run without Docker.
They check immediate streaming, authentication/cursors, HTTP errors, malformed
data, stream errors, and premature EOF.
