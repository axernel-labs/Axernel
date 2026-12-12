# Contributing

Open an issue before a large change, so we can agree on the approach first.

## Run the checks

CI runs these on every pull request, plus the console's story tests. Run each block from the repository root.

Go:

```sh
go build ./... && go vet ./... && go test ./...
make lint-go
```

`make lint-go` also reports older findings. CI only fails on the ones your change adds.

Console:

```sh
cd frontend
corepack pnpm install --frozen-lockfile
corepack pnpm -r lint
corepack pnpm -r typecheck
corepack pnpm test:run
```

Python runner:

```sh
cd runners/strands-python
uv run ruff check .
uv run ruff format --check .
uv run mypy
uv run pytest
```

## Generated code

CI fails if generated code is out of date. Run these from the repository root and commit the result:

| After changing | Run |
|---|---|
| `config/openapi.yaml` | `make generate-backend-api` and `(cd frontend && corepack pnpm --filter @axernel/web run generate:api)` |
| `supervisor/openapi.yaml` | `make generate-supervisor-api` |

## Where things are

| Folder | What it holds |
|---|---|
| `cmd`, `internal`, `pkg` | Backend and CLI |
| `sdk/go` | Go SDK |
| `supervisor` | Runs inside the sandbox |
| `runners/strands-python` | The agent runner |
| `frontend` | Web console |
| `deploy` | Docker Compose setup |
