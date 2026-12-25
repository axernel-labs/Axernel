# Axernel TypeScript SDK

The TypeScript SDK provides a client for the [Axernel API](https://github.com/axernel-labs/Axernel).

## Installation

Requires Node.js 22 or later.

```sh
npm install axernel
```

## Authentication

Create a project API token in the Axernel console and set the following environment variables.

```sh
export AXERNEL_URL="http://localhost:8000"
export AXERNEL_API_TOKEN="<your-api-token>"
```

## Create an agent

This example uses Zod 4 to define the agent's input and output schemas.

```sh
npm install zod@4
```

```typescript
import { Axernel } from "axernel";
import { z } from "zod";

const Question = z.object({ question: z.string() });
const Answer = z.object({ answer: z.string() });

const client = new Axernel();
const project = await client.projects.default();

await project.agents.create({
  name: "capital-finder-typescript",
  model: "deepseek-v4.1-flash",
  environment: "default",
  instructions: "Answer the question briefly.",
  inputSchema: z.toJSONSchema(Question),
  outputSchema: z.toJSONSchema(Answer),
  maxSteps: 10,
  timeoutMinutes: 5,
});
```

Agent names must be unique within a project. Once you've created an agent, you can reuse it across sessions.

## Run a session

Find the agent by name and start a session using its current version.

```typescript
const agent = await project.agents.find("capital-finder-typescript");

const session = await project.sessions.create({
  agentId: agent.id,
});

const run = await session.runs.create({
  input: Question.parse({
    question: "What is the capital of Australia?",
  }),
});

const finished = await run.wait();
await session.close();

console.log(finished.outputAs(Answer).answer);
```

The [complete example](https://github.com/axernel-labs/Axernel/blob/main/sdk/typescript/examples/quickstart.ts) reuses the agent by name, streams progress and prompts you for clarification when needed. Run it from the repository root with Node.js 22.6 or later and Corepack.

```sh
cd sdk/typescript
corepack pnpm install --frozen-lockfile
corepack pnpm build
node --experimental-strip-types examples/quickstart.ts "What is the capital of Australia?"
```

## Follow a run

Each call to `run.events()` replays the available history and follows the live stream. In the example above, replace `await run.wait()` with `await follow(run)`.

```typescript
import { EventType, type Run } from "axernel";

async function follow(run: Run): Promise<Run> {
  for await (const event of run.events()) {
    switch (event.type) {
      case EventType.Message:
        console.log(event.text);
        break;
      case EventType.ToolStarted:
        console.log("Started", event.name);
        break;
      case EventType.ToolFinished:
        console.log(event.name, event.status);
        break;
    }
  }

  return run.wait();
}
```

Use `run.audit()` to read redacted tool inputs and outputs. Match records to events by `toolCallId`.

```typescript
import { AuditType } from "axernel";

for await (const record of run.audit()) {
  if (record.type === AuditType.ToolOutput) {
    console.log(record.name, record.status, record.truncated);
  }
}
```

The activity stream can end while Axernel is still publishing artifacts. Use `run.wait()` to get the final result.

After a disconnect, the SDK checks the run and resumes from the last record received. If the sandbox has been deleted, the SDK raises an error with code `stream_source_lost`.

## Attach a file and download an artifact

This example uses a session whose agent accepts a question and produces a PDF artifact named `review`.

```typescript
import { Axernel } from "axernel";

const client = new Axernel();
const project = await client.projects.default();
const session = await project.sessions.get("8f6d14e2-e4ab-498c-bac4-158df9533eec");
const guide = await project.files.upload("guidelines.md", { mediaType: "text/markdown" });
const run = await session.runs.create({
  input: { question: "Does the proposal follow our guidelines?" },
  attachments: [{ fileId: guide.id, description: "Review guidelines" }],
});
const finished = await run.wait();
for (const artifact of finished.artifacts) {
  if (artifact.name === "review") await artifact.downloadTo("review.pdf");
}
```

Pass `attachments` to `project.sessions.create` to make a file available throughout a session. Use `client.organisation.files` for files shared across projects.

Use `project.files.list()` to find an existing upload and `project.files.get(fileId)` to read its metadata. Both `project.files.downloadTo(fileId, path)` and `artifact.downloadTo(path)` stream to a new file and fail if it already exists. Use `download` to read the contents into memory as a `Uint8Array`.

## Retries

The SDK retries reads, run creation and replies after network errors or HTTP 429, 502, 503 and 504. By default it waits 500 ms before the first retry and one second before the second. It does not retry session creation or file uploads. Event and audit streams handle reconnection separately.

Set `maxRetries` to change the number of retries. Set it to zero to disable them.

```typescript
const client = new Axernel({ maxRetries: 0 });
```

## Advanced usage

### Resume a request after a restart

Each call to `create()` or `reply()` on a session's runs gets a new idempotency key. Automatic retries reuse that key.

If a worker can restart before it receives the response, pass a stable key from your job queue. Use the same session, key and request on the next attempt.

```typescript
const run = await session.runs.create({
  input: { orderId: "12345" },
  idempotencyKey: "process-order-12345",
});
```

If Axernel already accepted the request, it returns the existing run. Reusing the key with different input in the same session returns an error.
