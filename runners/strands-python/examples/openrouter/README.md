# Direct OpenRouter runner examples

These are complete protocol-v2 run requests. The launcher copies the chosen request to a private temporary directory, replaces the local paths and supervisor URL, starts a small local submission supervisor, and invokes the Python runner. It prints the normal event stream as JSON lines and saves the exact effective request, events, audit records, diagnostics, and submissions under the printed state directory. Model calls go straight to OpenRouter; Bifrost is not involved.

The runner always requires the existing Go `agent-runtime` submission MCP to finish a run. `01` and `02` have no other MCP server. `03` connects directly to GitHub's hosted, read-only issues MCP with `GITHUB_TOKEN`; it does not use Bifrost. Keep both tokens in environment variables, never in these JSON files.

The three requests exercise:

- `01-reasoning.json`: a short reasoning problem using `deepseek/deepseek-r1`. Look for `assistant.reasoning` in the normal stream if OpenRouter returns readable reasoning through the Strands OpenAI adapter.
- `02-local-artifact.json`: local file tools and a required `report.md` artifact using `deepseek/deepseek-v4.1-flash`.
- `03-github-mcp.json`: GitHub `issue_read` through GitHub's read-only hosted MCP, then result submission. Set `GITHUB_TOKEN` to a GitHub PAT allowed to read the target repository.

Build a **native** Go submission binary first. From this checkout on macOS:

```sh
AGENTEXECUTION_DIR=/Users/asnaraya/projects/stackdome/stackdome-org/agentexecution
(cd "$AGENTEXECUTION_DIR" && go build -o /tmp/axernel-agent-runtime ./cmd/agent-runtime)
export AXERNEL_AGENT_RUNTIME=/tmp/axernel-agent-runtime
export OPENROUTER_API_KEY='your-openrouter-key'
export GITHUB_TOKEN='your-github-pat' # only required for 03
```

From the `axernel-strands-python` repository, run one request:

```sh
uv sync
uv run python scripts/run-openrouter-example.py examples/openrouter/01-reasoning.json
uv run python scripts/run-openrouter-example.py examples/openrouter/02-local-artifact.json
uv run python scripts/run-openrouter-example.py examples/openrouter/03-github-mcp.json
```

To check all three JSON contracts without credentials or network access:

```sh
for request in examples/openrouter/*.json; do
  uv run python scripts/run-openrouter-example.py --check "$request"
done
```

The output JSON contains `execution.finished`; its `status` tells you the runner outcome. Accepted result contents are in `submissions.json`, and tool inputs/results are in `audit.ndjson`. The local supervisor validates the example's summary field and required artifact, but is only a manual-test fixture, not the production supervisor.

OpenRouter's [API](https://openrouter.ai/docs/quickstart) uses `https://openrouter.ai/api/v1`. GitHub documents the [hosted MCP read-only URL](https://github.com/github/github-mcp-server/blob/main/docs/remote-server.md) and [PAT Authorization header](https://github.com/github/github-mcp-server#using-a-github-pat). Reasoning visibility depends on the chosen model, OpenRouter response, and what the Strands adapter exposes; no reasoning event is guaranteed.
