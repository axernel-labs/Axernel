# Axernel Python SDK

The Python SDK provides synchronous and asynchronous clients for the [Axernel API](https://github.com/axernel-labs/Axernel).

## Installation

Requires Python 3.11 or later.

```sh
pip install axernel
```

## Authentication

Create a project API token in the Axernel console and set the following environment variables.

```sh
export AXERNEL_URL="http://localhost:8000"
export AXERNEL_API_TOKEN="<your-api-token>"
```

## Create an agent

This example uses Pydantic 2 to define the agent's input and output schemas.

```sh
pip install "pydantic>=2,<3"
```

```python
from pydantic import BaseModel

from axernel import AgentParams, Axernel, SessionParams


class Question(BaseModel):
    question: str


class Answer(BaseModel):
    answer: str


with Axernel() as client:
    project = client.projects.default()

    project.agents.create(
        AgentParams(
            name="capital-finder-python",
            model="deepseek-v4.1-flash",
            environment="default",
            instructions="Answer the question briefly.",
            input_schema=Question.model_json_schema(),
            output_schema=Answer.model_json_schema(),
            max_steps=10,
            timeout_minutes=5,
        )
    )
```

Agent names must be unique within a project. Once you've created an agent, you can reuse it across sessions.

## Run a session

Find the agent by name and start a session using its current version. This example uses the `Question` and `Answer` models defined above.

```python
with Axernel() as client:
    project = client.projects.default()
    agent = project.agents.find("capital-finder-python")

    session = project.sessions.create(SessionParams(agent_id=agent.id))

    run = session.runs.create(input=Question(question="What is the capital of Australia?"))

    finished = run.wait()
    session.close()

    print(finished.output_as(Answer).answer)
```

The [complete example](https://github.com/axernel-labs/Axernel/blob/main/sdk/python/examples/quickstart.py) reuses the agent by name, streams progress and prompts you for clarification when needed. Run it from the repository root with Python 3.11 or later and uv.

```sh
uv run --project sdk/python --with 'pydantic>=2,<3' \
  sdk/python/examples/quickstart.py "What is the capital of Australia?"
```

## Follow a run

Each call to `run.events()` replays the available history and follows the live stream. In the example above, call `follow(run)` inside the `with` block in place of `run.wait()`.

```python
from axernel import MessageEvent, Run, ToolFinishedEvent, ToolStartedEvent


def follow(run: Run) -> Run:
    for event in run.events():
        match event:
            case MessageEvent(text=text):
                print(text)
            case ToolStartedEvent(name=name):
                print("Started", name)
            case ToolFinishedEvent(name=name, status=status):
                print(name, status)

    return run.wait()
```

With `AsyncAxernel`, use `async for event in run.events()` and `await run.wait()`.

While the client is open, use `run.audit()` to read redacted tool inputs and outputs. Match records to events by `tool_call_id`.

```python
from axernel import ToolOutputRecord

for record in run.audit():
    if isinstance(record, ToolOutputRecord):
        print(record.name, record.status, record.truncated)
```

The activity stream can end while Axernel is still publishing artifacts. Use `run.wait()` to get the final result.

After a disconnect, the SDK checks the run and resumes from the last record received. If the sandbox has been deleted, the SDK raises an error with code `stream_source_lost`.

## Attach a file and download an artifact

This example uses a session whose agent accepts a question and produces a PDF artifact named `review`.

```python
from axernel import Attachment, Axernel

with Axernel() as client:
    project = client.projects.default()
    session = project.sessions.get("8f6d14e2-e4ab-498c-bac4-158df9533eec")
    guide = project.files.upload("guidelines.md", media_type="text/markdown")
    run = session.runs.create(
        input={"question": "Does the proposal follow our guidelines?"},
        attachments=[Attachment(file_id=guide.id, description="Review guidelines")],
    )
    for artifact in run.wait().artifacts:
        if artifact.name == "review":
            artifact.download_to("review.pdf")
```

Pass `attachments` to `SessionParams` to make a file available throughout a session. Use `client.organisation.files` for files shared across projects.

Use `project.files.list()` to find an existing upload and `project.files.get(file_id)` to read its metadata. Both `project.files.download_to(file_id, path)` and `artifact.download_to(path)` stream to a new file and fail if it already exists. Use `download` to read the contents into memory as `bytes`.

## Retries

The SDK retries reads, run creation and replies after network errors or HTTP 429, 502, 503 and 504. By default it waits 500 ms before the first retry and one second before the second. It does not retry session creation or file uploads. Event and audit streams handle reconnection separately.

Set `max_retries` on `Axernel` or `AsyncAxernel` to change the number of retries. Set it to zero to disable them.

```python
client = Axernel(max_retries=0)
```

## Advanced usage

### Resume a request after a restart

Each call to `create()` or `reply()` on a session's runs gets a new idempotency key. Automatic retries reuse that key.

If a worker can restart before it receives the response, pass a stable key from your job queue. Use the same session, key and request on the next attempt.

```python
run = session.runs.create(
    input={"orderId": "12345"},
    idempotency_key="process-order-12345",
)
```

If Axernel already accepted the request, it returns the existing run. Reusing the key with different input in the same session returns an error.
