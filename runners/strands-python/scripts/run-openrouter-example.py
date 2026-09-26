"""Run one example against OpenRouter with a small local submission supervisor."""

import argparse
import json
import os
import subprocess
import sys
import tempfile
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from threading import Thread

from axernel_strands_runner.agent_config import credential_values
from axernel_strands_runner.protocol import RunRequest


def start_supervisor(
    request: RunRequest,
) -> tuple[ThreadingHTTPServer, Thread, list[dict[str, object]]]:
    submissions: list[dict[str, object]] = []
    path = f"/internal/v1/runs/{request.run_id}/submissions"
    required_artifacts = [item for item in request.artifacts.requirements if item.required]

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, format: str, *args: object) -> None:
            pass

        def reply(self, value: dict[str, object]) -> None:
            data = json.dumps(value).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def do_GET(self) -> None:
            if self.path != path:
                self.send_error(404)
                return
            self.reply(
                {
                    "submissions": submissions,
                    "maxAttempts": 20,
                    "outputSchema": request.configuration.output_schema,
                }
            )

        def do_POST(self) -> None:
            if self.path != path:
                self.send_error(404)
                return
            try:
                size = int(self.headers.get("Content-Length", "0"))
                value = json.loads(self.rfile.read(min(size, 1_048_576)))
            except (ValueError, json.JSONDecodeError):
                self.send_error(400)
                return
            if not isinstance(value, dict):
                self.send_error(400)
                return

            errors: list[str] = []
            kind = value.get("kind")
            if kind == "result":
                result = value.get("value")
                if not isinstance(result, dict) or not isinstance(result.get("summary"), str):
                    errors.append("result.value.summary must be a string")
                for artifact in required_artifacts:
                    if not (Path(request.artifacts.directory) / artifact.file_name).is_file():
                        errors.append(f"required artifact {artifact.file_name} is missing")
            elif kind == "needs_input":
                if not isinstance(value.get("questions"), list) or not value["questions"]:
                    errors.append("needs_input requires questions")
            elif kind == "unable_to_complete":
                if not isinstance(value.get("reason"), str) or not value["reason"].strip():
                    errors.append("unable_to_complete requires a reason")
            else:
                errors.append("unknown submission kind")

            attempt = len(submissions) + 1
            record = {
                "attempt": attempt,
                "accepted": not errors,
                "submission": value,
                "errors": errors,
            }
            submissions.append(record)
            self.reply({"accepted": not errors, "attempt": attempt, "errors": errors})

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    thread = Thread(target=server.serve_forever, daemon=True)
    thread.start()
    return server, thread, submissions


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("request", type=Path, help="One examples/openrouter/*.json request")
    parser.add_argument(
        "--check", action="store_true", help="Validate JSON without contacting services"
    )
    args = parser.parse_args()

    template = json.loads(args.request.read_text())
    if args.check:
        RunRequest.model_validate(template)
        print(f"Valid request: {args.request}")
        return 0

    runtime = Path(os.environ.get("AXERNEL_AGENT_RUNTIME", ""))
    if not runtime.is_absolute() or not runtime.is_file() or not os.access(runtime, os.X_OK):
        parser.error("AXERNEL_AGENT_RUNTIME must be an absolute path to a native Go executable")
    if not os.environ.get("OPENROUTER_API_KEY"):
        parser.error("OPENROUTER_API_KEY is required")

    state = Path(tempfile.mkdtemp(prefix="axernel-openrouter-"))
    workspace = state / "workspace"
    workspace.mkdir()
    (state / "sessions").mkdir()
    (workspace / "artifacts").mkdir()
    template["sessionDirectory"] = str(state / "sessions")
    template["workingDirectory"] = str(workspace)
    template["artifacts"]["directory"] = str(workspace / "artifacts")
    template["submission"]["runtimeExecutable"] = str(runtime)

    preliminary = RunRequest.model_validate(template)
    credential_values(preliminary, os.environ)
    server, thread, submissions = start_supervisor(preliminary)
    template["submission"]["supervisorUrl"] = f"http://127.0.0.1:{server.server_port}"
    request = RunRequest.model_validate(template)
    request_path = state / "request.json"
    request_path.write_text(
        json.dumps(request.model_dump(by_alias=True, exclude_none=True), indent=2)
    )
    print(f"Request: {request_path}", flush=True)
    print(f"State and output: {state}", flush=True)

    diagnostics_path = state / "diagnostics.log"
    events_path = state / "events.ndjson"
    audit_path = state / "audit.ndjson"
    environment = {**os.environ, "AXERNEL_AUDIT_PATH": str(audit_path)}
    command = [
        "bash",
        "-c",
        'umask 077; exec 3>"$AXERNEL_AUDIT_PATH"; exec uv run python -m axernel_strands_runner',
    ]
    try:
        with diagnostics_path.open("wb") as diagnostics, events_path.open("wb") as events:
            process = subprocess.Popen(
                command,
                cwd=Path(__file__).resolve().parents[1],
                env=environment,
                stdin=subprocess.PIPE,
                stdout=subprocess.PIPE,
                stderr=diagnostics,
            )
            assert process.stdin is not None and process.stdout is not None
            process.stdin.write(request_path.read_bytes())
            process.stdin.close()
            try:
                for line in process.stdout:
                    events.write(line)
                    events.flush()
                    sys.stdout.buffer.write(line)
                    sys.stdout.buffer.flush()
                return process.wait()
            except KeyboardInterrupt:
                process.terminate()
                return process.wait()
    finally:
        (state / "submissions.json").write_text(json.dumps(submissions, indent=2))
        server.shutdown()
        server.server_close()
        thread.join()
        print(f"\nSubmissions: {state / 'submissions.json'}", flush=True)
        print(f"Audit: {audit_path}", flush=True)
        print(f"Diagnostics: {diagnostics_path}", flush=True)


if __name__ == "__main__":
    raise SystemExit(main())
