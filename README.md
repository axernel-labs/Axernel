# Axernel

Axernel is an open-source platform for deploying and running AI agents in isolated sandboxes.

Axernel provides a self-hosted alternative to the [OpenAI Agents API](https://developers.openai.com/api/docs/guides/agents-api/overview) and [Claude Managed Agents](https://platform.claude.com/docs/en/managed-agents/overview). Each agent specifies its instructions, model, tools, execution environment and output schema.

> Axernel is in alpha. APIs may change between releases.

## Features

- **Sandbox isolation** — Run each session in a separate Docker or [Modal](https://modal.com) sandbox.
- **Checkpoints** — Resume a session in a new sandbox.
- **Structured outputs** — Validate agent results against JSON Schema.
- **Observability** — Inspect execution events, artifacts, token usage and costs.
- **Model providers** — Configure OpenAI-compatible APIs and spending limits.
- **Tools and skills** — Connect remote MCP servers and add skill bundles.
- **Access control** — Manage organisations, projects, roles, secrets and API tokens.
- **Interfaces** — Web console, HTTP API, CLI and SDKs for [Go](#go-sdk), [Python](sdk/python/README.md) and [TypeScript](sdk/typescript/README.md).

## Quickstart

### Prerequisites

- Docker with Compose v2
- An [OpenRouter](https://openrouter.ai) API key

Follow the [deployment guide](deploy/README.md) to run Axernel locally using the published container images.

## Creating an agent with the CLI

### Authentication

Build the CLI from the repository root with Go 1.27.1 or later and sign in to the local server.

```sh
go build -o axernel ./cmd/axernel
./axernel login --server http://127.0.0.1:8000
```

Enter the code from the terminal in the browser. Select your organisation and project, then grant the following permissions.

| Scope | Permissions |
|---|---|
| Project | Agents `create` · Agent environments `list` |
| Organisation | Projects `list` and `read` · Configured models `list` |

### Agent definition

Create a file named `agent.yaml`.

```yaml
version: v1
name: capital-finder
model: deepseek-v4.1-flash
environment: default
spec:
  harness: pi
  instructions: Answer the question briefly.
  inputSchema:
    type: object
    properties:
      question: { type: string }
    required: [question]
  outputSchema:
    type: object
    properties:
      answer: { type: string }
    required: [answer]
    additionalProperties: false
  limits:
    maxSteps: 10
    timeoutMinutes: 5
```

The `harness` field accepts `pi` or `strands`. New agents use Pi by default. The selected environment must include the harness.

To add tools such as Git, jq or Python to an agent’s sandbox, [create a custom environment](deploy/custom-environments.md).

### Import the agent

List the available projects. Replace `PROJECT_ID` with the ID of the target project.

```sh
./axernel project list
./axernel agent import --project PROJECT_ID --file agent.yaml
```

Open the agent in the web console and start a session.

## Go SDK

### Installation

The Go SDK requires Go 1.27.1 or later.

```sh
go get github.com/axernel-labs/axernel/sdk/go@latest
```

To install a specific version, specify the release tag without the `sdk/go/` prefix.

```sh
go get github.com/axernel-labs/axernel/sdk/go@v0.2.0
```

### Authentication

Create a project API token in the web console.

| Environment variable | Description |
|---|---|
| `AXERNEL_URL` | Axernel server URL |
| `AXERNEL_API_TOKEN` | Project API token |

```sh
export AXERNEL_URL=http://127.0.0.1:8000
export AXERNEL_API_TOKEN='<your-api-token>'
```

<details>
<summary>API token permissions for this example</summary>

| Scope | Permissions |
|---|---|
| Project | Agents `create`, `read`, `list` · Agent environments `list` · Sessions `create`, `close` · Runs `create`, `read` |
| Organisation | Projects `list` · Configured models `list` |

</details>

### Create an agent

```go
import axernel "github.com/axernel-labs/axernel/sdk/go"

type Question struct {
	Question string `json:"question"`
}

type Answer struct {
	Answer string `json:"answer" jsonschema:"the answer in one sentence"`
}

client, err := axernel.NewClientFromEnv() // AXERNEL_URL and AXERNEL_API_TOKEN
project, err := client.Projects.Default(ctx)

_, err = project.Agents.Create(ctx, axernel.AgentParams{
	Name:           "capital-finder-go",
	Model:          "deepseek-v4.1-flash",
	Environment:    "default",
	Instructions:   "Answer the question briefly.",
	InputSchema:    axernel.SchemaOf[Question](),
	OutputSchema:   axernel.SchemaOf[Answer](),
	MaxSteps:       10,
	TimeoutMinutes: 5,
})
```

Agent names must be unique within a project. Once you've created an agent, you can reuse it across sessions.

### Run a session

Find the agent by name and start a session using its current version.

```go
agent, err := project.Agents.Find(ctx, "capital-finder-go")

session, err := project.Sessions.Create(ctx, axernel.SessionParams{
	AgentID: agent.ID,
})
defer session.Close(ctx)

run, err := session.Runs.Create(ctx, axernel.RunParams{
	Input: Question{Question: "What is the capital of Australia?"},
})
run, err = run.Wait(ctx)

var answer Answer
err = run.Decode(&answer) // The capital of Australia is Canberra.
```

### Stream execution events

To follow a run in progress, read its events before calling `run.Wait(ctx)`.

```go
for event, err := range run.Events(ctx) {
	if err != nil {
		break
	}
	fmt.Println(event.Type, event.ToolName, event.Text)
}
```

See the [complete example](sdk/go/examples/quickstart/main.go) for error handling and session cleanup.

The [OpenAPI specification](config/openapi.yaml) documents the HTTP API.

## Architecture

| Component | Responsibility |
|---|---|
| Backend | Serves the HTTP API and web console, manages sessions and stores application data in PostgreSQL. |
| [Compute provider](pkg/compute) | Provisions and terminates sandboxes. Axernel includes [Docker and Modal implementations](internal/compute). |
| [Bifrost](https://github.com/maximhq/bifrost) | Routes model and MCP requests and enforces spending limits. |
| Supervisor | Manages agent execution within a sandbox, validates submissions and captures checkpoints. |

## Security

The default Docker Compose deployment mounts the host's Docker socket into the backend container. With a rootful Docker daemon, access to this socket grants root-level privileges on the host.

Run Axernel on a dedicated host and configure HTTPS for external access.

See [SECURITY.md](SECURITY.md) for instructions on reporting vulnerabilities.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and testing instructions.

## Licence

[Apache 2.0](LICENSE)
