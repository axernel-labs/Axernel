"""Exercise the packaged Linux runner and Go MCP against a local gateway.

Build the image first, then run: python3 scripts/verify-container.py
"""

import json
import subprocess
import tempfile
import uuid
from collections import defaultdict
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from queue import Queue
from threading import Thread
from typing import ClassVar

IMAGE = "axernel-strands-python:local"
MODEL_KEY = "local-test-key"
OUTPUT_SCHEMA = {
    "type": "object",
    "properties": {"summary": {"type": "string"}},
    "required": ["summary"],
    "additionalProperties": False,
}
SUBMIT = "submission_submit_response"
TOOL_CALLS = {
    "artifact": (
        (SUBMIT, {"kind": "result", "value": {"summary": f"artifact ready {MODEL_KEY}"}}),
        (
            "write",
            {
                "path": "/shared/workspace/artifacts/artifact-run/report.txt",
                "content": "qualified artifact\n",
            },
        ),
        (SUBMIT, {"kind": "result", "value": {"summary": "artifact ready"}}),
    ),
    "question": (
        (
            SUBMIT,
            {
                "kind": "needs_input",
                "questions": [{"id": "answer", "prompt": "What is the answer?"}],
            },
        ),
    ),
    "unable": (
        (SUBMIT, {"kind": "unable_to_complete", "reason": "The required resource is unavailable."}),
    ),
    "step": (("read", {"path": "/shared/workspace/marker.txt"}),),
    "skill": (
        ("skills", {"skill_name": "review"}),
        (SUBMIT, {"kind": "result", "value": {"summary": "skill applied"}}),
    ),
    "reply": ((SUBMIT, {"kind": "result", "value": {"summary": "continued"}}),),
    "crash": (
        ("shell", {"command": "sleep 10"}),
        (SUBMIT, {"kind": "result", "value": {"summary": "resumed after interruption"}}),
    ),
    "unexpected": ((SUBMIT, {"kind": "result", "value": {"summary": "skill applied"}}),),
}


def completion_chunk(delta: dict, finish_reason: str | None = None) -> dict:
    return {
        "id": "chatcmpl-local",
        "object": "chat.completion.chunk",
        "created": 1,
        "model": "test/model",
        "choices": [{"index": 0, "delta": delta, "finish_reason": finish_reason}],
    }


class Gateway(BaseHTTPRequestHandler):
    root: ClassVar[Path]
    attempts: ClassVar[dict[str, int]] = defaultdict(int)
    calls: ClassVar[dict[str, int]] = defaultdict(int)
    model_messages: ClassVar[list[str]] = []

    def log_message(self, format: str, *args: object) -> None:
        pass

    def read_json(self) -> dict:
        length = int(self.headers["Content-Length"])
        return json.loads(self.rfile.read(length))

    def write_json(self, value: dict) -> None:
        body = json.dumps(value).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self) -> None:
        if self.path.endswith("/submissions"):
            self.write_json({"submissions": [], "maxAttempts": 20, "outputSchema": OUTPUT_SCHEMA})
            return
        self.send_error(404)

    def do_POST(self) -> None:
        if self.path.endswith("/submissions"):
            run_id = self.path.split("/")[-2]
            submission = self.read_json()
            self.attempts[run_id] += 1
            artifact = self.root / "workspace" / "artifacts" / run_id / "report.txt"
            accepted = (
                submission.get("kind") != "result" or run_id != "artifact-run" or artifact.is_file()
            )
            self.write_json(
                {
                    "accepted": accepted,
                    "attempt": self.attempts[run_id],
                    "errors": [] if accepted else ['required artifact "report" is missing'],
                }
            )
            return
        if self.path == "/v1/chat/completions":
            self.model_response(self.read_json())
            return
        self.send_error(404)

    def model_response(self, request: dict) -> None:
        messages = request["messages"]
        serialized = json.dumps(messages)
        self.model_messages.append(serialized)
        last_user = next(
            (message for message in reversed(messages) if message["role"] == "user"), {}
        )
        prompt = json.dumps(last_user)
        if "toRunId" in prompt:
            scenario = "reply"
        else:
            scenario = next(
                (
                    name
                    for name in (
                        "artifact",
                        "question",
                        "unable",
                        "missing",
                        "step",
                        "skill",
                        "crash",
                    )
                    if f"{name}-task" in serialized
                ),
                "unexpected",
            )
        self.calls[scenario] += 1
        call = self.calls[scenario]
        if scenario == "missing":
            self.stream_text("I stopped without a submission.")
            return
        actions = TOOL_CALLS[scenario]
        name, args = actions[min(call - 1, len(actions) - 1)]
        self.stream_tool(name, f"{scenario}-{call}", args)

    def stream_chunks(self, chunks: list[dict]) -> None:
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.end_headers()
        for chunk in chunks:
            self.wfile.write(f"data: {json.dumps(chunk)}\n\n".encode())
        self.wfile.write(b"data: [DONE]\n\n")

    def stream_tool(self, name: str, call_id: str, args: dict) -> None:
        self.stream_chunks(
            [
                completion_chunk(
                    {
                        "role": "assistant",
                        "tool_calls": [
                            {
                                "index": 0,
                                "id": call_id,
                                "type": "function",
                                "function": {"name": name, "arguments": json.dumps(args)},
                            }
                        ],
                    }
                ),
                completion_chunk({}, "tool_calls"),
            ]
        )

    def stream_text(self, message: str) -> None:
        self.stream_chunks(
            [
                completion_chunk({"role": "assistant", "content": message}),
                completion_chunk({}, "stop"),
            ]
        )


def request(port: int, run_id: str, input_value: dict, *, session_id: str | None = None) -> dict:
    endpoint = f"http://host.docker.internal:{port}"
    value = {
        "protocolVersion": 2,
        "runId": run_id,
        "runAttempt": 1,
        "sessionDirectory": "/shared/sessions",
        "workingDirectory": "/shared/workspace",
        "secretEnvironmentVariables": [],
        "configuration": {
            "instructions": "Complete the requested task and submit the outcome.",
            "outputSchema": OUTPUT_SCHEMA,
            "mcpServers": {},
            "skills": ["/shared/skills/review"] if run_id == "skill-run" else [],
        },
        "submission": {
            "runtimeExecutable": "/opt/axernel/agent-runtime",
            "supervisorUrl": endpoint,
        },
        "artifacts": {
            "directory": f"/shared/workspace/artifacts/{run_id}",
            "requirements": (
                [{"name": "report", "fileName": "report.txt", "required": True}]
                if run_id == "artifact-run"
                else []
            ),
        },
        "input": input_value,
        "model": {
            "baseUrl": f"{endpoint}/v1",
            "modelId": "test/model",
            "apiKeyEnvironmentVariable": "LOCAL_MODEL_KEY",
            "contextWindowLimit": 200000,
            "maxOutputTokens": 1024,
        },
        "limits": {"maxSteps": 2 if run_id == "step-run" else 8},
    }
    if session_id is not None:
        value["sessionId"] = session_id
    return value


def run(root: Path, value: dict) -> tuple[list[dict], list[dict]]:
    run_id = value["runId"]
    result = subprocess.run(
        [
            "docker",
            "run",
            "--rm",
            "-i",
            "--add-host",
            "host.docker.internal:host-gateway",
            "-v",
            f"{root}:/shared",
            "-e",
            f"LOCAL_MODEL_KEY={MODEL_KEY}",
            "--entrypoint",
            "/bin/sh",
            IMAGE,
            "-c",
            f"exec 3>/shared/{run_id}.audit; exec /opt/axernel/strands-runner",
        ],
        input=json.dumps(value),
        text=True,
        capture_output=True,
        timeout=120,
        check=False,
    )
    events = [json.loads(line) for line in result.stdout.splitlines()]
    audit = [json.loads(line) for line in (root / f"{run_id}.audit").read_text().splitlines()]
    assert events, f"{run_id}: no events; exit={result.returncode}; stderr={result.stderr}"
    assert events[-1]["type"] == "execution.finished", (run_id, events, result.stderr)
    assert result.returncode == (
        0 if events[-1]["status"] in {"completed", "needs_input", "unable_to_complete"} else 1
    ), (run_id, result.returncode, events, result.stderr)
    return events, audit


def verify_interrupted_retry(root: Path, port: int) -> None:
    original = request(port, "crash-run", {"data": {"task": "crash-task"}})
    container = f"axernel-python-crash-{uuid.uuid4().hex[:12]}"
    process = subprocess.Popen(
        [
            "docker",
            "run",
            "--rm",
            "-i",
            "--name",
            container,
            "--add-host",
            "host.docker.internal:host-gateway",
            "-v",
            f"{root}:/shared",
            "-e",
            f"LOCAL_MODEL_KEY={MODEL_KEY}",
            "--entrypoint",
            "/bin/sh",
            IMAGE,
            "-c",
            "exec 3>/shared/crash-first.audit; exec /opt/axernel/strands-runner",
        ],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    assert process.stdin is not None and process.stdout is not None
    process.stdin.write(json.dumps(original))
    process.stdin.close()
    output: Queue[str | None] = Queue()

    def collect_events() -> None:
        assert process.stdout is not None
        for line in process.stdout:
            output.put(line)
        output.put(None)

    reader = Thread(target=collect_events, daemon=True)
    reader.start()
    events: list[dict] = []
    try:
        while True:
            line = output.get(timeout=60)
            assert line is not None, "First runner exited before the tool started"
            event = json.loads(line)
            events.append(event)
            if event["type"] == "tool.started":
                break
        session_id = next(
            event["sessionId"] for event in events if event["type"] == "session.ready"
        )
        snapshot = (
            root
            / "sessions"
            / session_id
            / "session"
            / session_id
            / "scopes"
            / "agent"
            / "axernel-agent"
            / "snapshots"
            / "snapshot_latest.json"
        )
        assert snapshot.is_file(), "The interrupted turn has no saved snapshot"
        subprocess.run(["docker", "kill", container], capture_output=True, check=True, timeout=20)
        assert process.wait(timeout=20) != 0
        reader.join(timeout=5)

        retry = {**original, "runAttempt": 2, "sessionId": session_id, "resumeInterrupted": True}
        resumed, _ = run(root, retry)
        assert resumed[0]["mode"] == "resumed"
        assert resumed[-1]["status"] == "completed"
        assert resumed[-1]["sessionId"] == session_id
        assert Gateway.model_messages[-1].count("crash-task") == 1
        assert Gateway.attempts["crash-run"] == 1
        print("interrupted same-run retry without duplicate prompt: passed")
    finally:
        if process.poll() is None:
            subprocess.run(["docker", "kill", container], capture_output=True, timeout=20)
            process.wait(timeout=20)
        reader.join(timeout=5)


def verify() -> None:
    with tempfile.TemporaryDirectory(prefix="axernel-python-container-") as directory:
        root = Path(directory)
        (root / "workspace").mkdir()
        (root / "workspace" / "marker.txt").write_text("marker\n")
        skill = root / "skills" / "review"
        skill.mkdir(parents=True)
        (skill / "SKILL.md").write_text(
            "---\nname: review\ndescription: Reviews code.\n---\nFollow PACKAGED_SKILL_MARKER.\n"
        )
        Gateway.root = root
        server = ThreadingHTTPServer(("0.0.0.0", 0), Gateway)
        thread = Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            port = server.server_address[1]
            artifact, audit = run(
                root, request(port, "artifact-run", {"data": {"task": "artifact-task"}})
            )
            assert artifact[-1]["status"] == "completed", (artifact, audit)
            assert Gateway.attempts["artifact-run"] == 2
            assert not any(event["type"] == "assistant.message" for event in artifact)
            assert (
                root / "workspace" / "artifacts" / "artifact-run" / "report.txt"
            ).read_text() == "qualified artifact\n"
            assert any(item["toolName"] == "write" for item in audit)
            assert MODEL_KEY not in json.dumps(audit)
            print("artifact repair, Go MCP, audit redaction: passed")

            question, _ = run(
                root, request(port, "question-run", {"data": {"task": "question-task"}})
            )
            assert question[-1]["status"] == "needs_input"
            session_id = question[-1]["sessionId"]
            reply, _ = run(
                root,
                request(
                    port,
                    "reply-run",
                    {
                        "reply": {
                            "toRunId": "question-run",
                            "answers": [{"questionId": "answer", "value": "42"}],
                        }
                    },
                    session_id=session_id,
                ),
            )
            assert reply[0]["mode"] == "resumed"
            assert reply[-1]["status"] == "completed"
            assert "question-task" in Gateway.model_messages[-1]
            print("needs_input, saved session, reply: passed")

            unable, _ = run(root, request(port, "unable-run", {"data": {"task": "unable-task"}}))
            assert unable[-1]["status"] == "unable_to_complete"
            missing, _ = run(root, request(port, "missing-run", {"data": {"task": "missing-task"}}))
            assert missing[-1]["error"]["code"] == "SUBMISSION_MISSING"
            step, _ = run(root, request(port, "step-run", {"data": {"task": "step-task"}}))
            assert step[-1].get("error", {}).get("code") == "STEP_LIMIT_REACHED", step
            print("unable, missing submission, step limit: passed")

            selected, _ = run(root, request(port, "skill-run", {"data": {"task": "skill-task"}}))
            assert selected[-1]["status"] == "completed"
            assert "PACKAGED_SKILL_MARKER" in Gateway.model_messages[-1]
            print("selected skill: passed")

            missing_state, _ = run(
                root,
                request(
                    port,
                    "missing-state-run",
                    {"data": {"task": "never starts"}},
                    session_id="absent-session",
                ),
            )
            assert missing_state[-1]["error"]["code"] == "SESSION_NOT_FOUND"
            print("explicit missing resume: passed")

            verify_interrupted_retry(root, port)
        finally:
            server.shutdown()
            server.server_close()
            thread.join()


if __name__ == "__main__":
    verify()
