# Axernel

Axernel is an open-source, self-hosted platform for running AI agents in isolated sandboxes. It is an alternative to the [OpenAI Agents API](https://developers.openai.com/api/docs/guides/agents-api/overview) and [Claude Managed Agents](https://platform.claude.com/docs/en/managed-agents/overview) that you run yourself, with the models you choose.

You define an agent once: its instructions, model, tools and the result it must return. Axernel runs each session in its own sandbox and gives you the result, the files and a record of what happened.

> Axernel is alpha software. The APIs are generally stable, but breaking changes can still happen.

## What you get

- **Compute providers:** sandboxes run on Docker or [Modal](https://modal.com). Each one is an adapter behind a [common interface](pkg/compute), so the rest of Axernel doesn't depend on where sandboxes run. More providers are coming soon.
- **Checkpoints** to resume a session in a new sandbox
- **Structured results**, checked against the JSON Schema you give the agent
- **Live activity, files and costs** for every run
- **Models** from any OpenAI-compatible API, with spending limits
- **Tools** through remote MCP servers and skill bundles
- **Teams:** organisations, projects, roles, secrets and API tokens
- A web console, an HTTP API, a CLI and a Go SDK

## Quickstart

You need Docker with Compose v2 and an [OpenRouter](https://openrouter.ai) API key. Follow [deploy/README.md](deploy/README.md). It uses published images, so there is nothing to build.

## Create an agent from a file

Build the CLI (needs Go 1.27) and sign in:

```sh
go build -o axernel ./cmd/axernel
./axernel login --server http://127.0.0.1:8000
```

In the browser, enter the code from your terminal, choose your organisation and project, and tick:

- **Project grants:** Agents `create`, Agent environments `list`
- **Organisation grants:** Projects `list` and `read`, Configured models `list`

Save this as `agent.yaml`:

```yaml
version: v1
name: capital-finder
model: deepseek-v4.1-flash
environment: default
spec:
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

Then import it:

```sh
./axernel project list
./axernel agent import --project <project id> --file agent.yaml
```

You can now start a session with it in the console.

## Go SDK

Define an agent:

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

agent, err := project.Agents.Create(ctx, axernel.AgentParams{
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

Run it and read the answer:

```go
session, err := project.Sessions.Create(ctx, axernel.SessionParams{AgentID: agent.ID})
defer session.Close(ctx)

run, err := session.Runs.Create(ctx, axernel.RunParams{
	Input: Question{Question: "What is the capital of Australia?"},
})
run, err = run.Wait(ctx)

var answer Answer
err = run.Decode(&answer) // The capital of Australia is Canberra.
```

Or watch it work:

```go
for event, err := range run.Events(ctx) {
	if err != nil {
		break
	}
	fmt.Println(event.Type, event.ToolName, event.Text)
}
```

Error handling is left out here. See the [complete program](sdk/go/examples/quickstart/main.go).

<details>
<summary>API token permissions for this example</summary>

Create the token in the console, for your project.

| Scope | Permissions |
|---|---|
| Project | Agents `create`, `read`, `list` · Agent environments `list` · Sessions `create`, `close` · Runs `create`, `read` |
| Organisation | Projects `list` · Configured models `list` |

</details>

Using another language? Call the HTTP API described in [config/openapi.yaml](config/openapi.yaml).

## How it works

| Part | What it does |
|---|---|
| Backend | Serves the API and console, and starts sandboxes. Stores its data in PostgreSQL |
| Compute provider | Creates and deletes sandboxes. Docker and Modal adapters are in [internal/compute](internal/compute) |
| [Bifrost](https://github.com/maximhq/bifrost) | Carries model and MCP calls, and applies spending limits |
| Sandbox | Runs one session. A supervisor inside it runs the agent and checks its result |

## Before you put it on a server

The backend controls Docker through the host's Docker socket, which gives it root-level control of that machine. Use a dedicated host, and put HTTPS in front of Axernel.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report security problems as described in [SECURITY.md](SECURITY.md), not in a public issue.

## Licence

[Apache 2.0](LICENSE)
