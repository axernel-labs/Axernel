# Supervisor integration tests

Ginkgo runs the real supervisor image with a fresh container, temporary workspace
and state storage, a random localhost port, and a generated supervisor token per test.
The initial test covers authenticated health and idle status. No model requests are
made. Tokenless scenarios and task execution are the next slice.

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
- `sandbox_helpers_test.go`: Docker lifecycle and typed supervisor API calls.
- `run_test.go`: readable behavior tests.
