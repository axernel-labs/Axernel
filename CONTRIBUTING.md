# Contributing

Open an issue before a large change, so we can agree on the approach first.

Use Ginkgo v2 and Gomega for all Go tests, including CLI, SDK and supervisor tests.

## Run the checks

Run each block from the repository root. CI also runs the console's story tests.

### Go

```sh
go build ./... && go vet ./... && go test ./...
make lint-go
```

`make lint-go` also reports older findings. CI only fails on the ones your change adds.

### Console

```sh
cd frontend
corepack pnpm install --frozen-lockfile
corepack pnpm -r lint
corepack pnpm -r typecheck
corepack pnpm test:run
```

### Pi runner

Use Node.js 22.19 or later. Corepack selects the pnpm version specified in `package.json`.

```sh
cd runners/pi-typescript
corepack pnpm install --frozen-lockfile --ignore-scripts
corepack pnpm test
```

### Strands runner

```sh
cd runners/strands-python
uv run --frozen ruff check .
uv run --frozen ruff format --check .
uv run --frozen mypy
uv run --frozen pytest
```

### Supervisor integration tests

Run the [integration suite](supervisor/integration/README.md) with each runner.
The tests use Docker and a local model server. No provider credentials are required.

```sh
AXERNEL_TEST_RUNNER=pi make test-supervisor-integration
AXERNEL_TEST_RUNNER=strands make test-supervisor-integration
```

## Generated code

CI checks that generated code is up to date. After changing an OpenAPI specification, regenerate the affected clients from the repository root and commit the changes.

On a fresh checkout, install the TypeScript SDK dependencies before generating its client.

```sh
(cd sdk/typescript && corepack pnpm install --frozen-lockfile --ignore-scripts)
```

| Specification | Command |
|---|---|
| `config/openapi.yaml` | `make generate-backend-api generate-python-api generate-typescript-api` |
| `supervisor/openapi.yaml` | `make generate-supervisor-api` |

The backend specification references the supervisor's event and audit schemas. Regenerate the backend clients when changing those schemas.

Regenerate the console client after changing the backend API.

```sh
cd frontend
corepack pnpm --filter @axernel/web run generate:api
```

## Where things are

| Folder | What it holds |
|---|---|
| `cmd`, `internal`, `pkg` | Backend and CLI |
| `sdk/go` | Go SDK · [Release process](sdk/go/RELEASING.md) |
| `sdk/python` | Python SDK · [Release process](sdk/python/RELEASING.md) |
| `sdk/typescript` | TypeScript SDK · [Release process](sdk/typescript/RELEASING.md) |
| `supervisor` | Runs inside the sandbox |
| `runners/pi-typescript` | Pi runner (TypeScript) |
| `runners/strands-python` | Strands runner (Python) |
| `frontend` | Web console |
| `deploy` | Docker Compose setup |
