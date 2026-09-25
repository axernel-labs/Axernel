# Strands runner integration tests

This opt-in Ginkgo suite has two tests:

- **Live gateway:** starts pinned Bifrost in Docker with no MCP clients, registers GitHub through Bifrost's API, then creates separate model-only and GitHub-MCP-only virtual keys. It builds the Strands executable and invokes it with the existing Go submission MCP. A small supervisor accepts only the exact title of `Stackdome/Stackdome` issue 91. The test checks the terminal event, accepted result, and both MCP calls.
- **Session reply:** uses a scripted local model, the compiled runner, and the real Go submission MCP. One process submits `needs_input`; a second process reads the saved session, receives the answer, and submits a result. This test needs no Bifrost or upstream credentials, so its outcome is repeatable.

Prerequisites for both tests: `pnpm install --frozen-lockfile` and a **host-native** `agent-runtime` executable. The suite does not build `agent-runtime`; its source currently lives outside this repository. The live gateway test also needs Docker, an OpenRouter API key, and a GitHub token that can use the GitHub Copilot read-only MCP endpoint.

From the repository root:

```sh
export OPENROUTER_API_KEY=...
export GITHUB_TOKEN=...
export AXERNEL_AGENT_RUNTIME=/absolute/path/to/agent-runtime
go test -tags=integration -v ./runners/strands/integration
```

To run only the deterministic session test, set `AXERNEL_AGENT_RUNTIME` and use:

```sh
go test -tags=integration -v ./runners/strands/integration -ginkgo.focus='resumes a needs-input session'
```

Each test prints its evidence path and writes under `runners/strands/integration/out/<run-id>/`, which Git ignores. The live test writes `request.json`, `events.ndjson`, `audit.ndjson`, `submission.json`, and `summary.json`. The session test writes these files in `ask/` and `reply/`, plus one overall `summary.json`. The requests contain credential **references**, not credential values; the Bifrost config also uses environment references. The live test passes only temporary virtual keys to the runner, not upstream OpenRouter or GitHub credentials. The session test stores state in a temporary directory shared by its two runner processes, then removes that directory after the test.

The model is live, so its path through the task can vary. The assertions concern the observable contract: it must call GitHub MCP, submit through the Go MCP, and provide the exact title. Ordinary deterministic process tests remain in `runners/strands/test` and do not require Docker or credentials.
