"""Run one protocol-v2 request with stdout events and fd 3 tool audit records."""

import os
import signal
import sys
from datetime import UTC, datetime
from threading import Event

from axernel_strands_runner.runner import execute_run
from axernel_strands_runner.transport import run_process


def main() -> int:
    try:
        os.fstat(3)
        audit = os.fdopen(3, "wb", buffering=0, closefd=False)
    except OSError:
        sys.stderr.write("Runner audit channel is unavailable.\n")
        return 1

    cancelled = Event()

    def cancel(_signal: int, _frame: object) -> None:
        cancelled.set()

    previous_int = signal.signal(signal.SIGINT, cancel)
    previous_term = signal.signal(signal.SIGTERM, cancel)
    try:
        return run_process(
            sys.stdin.buffer,
            sys.stdout.buffer,
            sys.stderr.buffer,
            audit,
            execute_run,
            lambda: datetime.now(UTC),
            cancelled,
        )
    finally:
        signal.signal(signal.SIGINT, previous_int)
        signal.signal(signal.SIGTERM, previous_term)


if __name__ == "__main__":
    raise SystemExit(main())
