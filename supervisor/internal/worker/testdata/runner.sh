#!/bin/sh
set -eu
IFS= read -r request
printf '%s\n' "$request" > "$REQUEST_FILE"
printf '%s\n' '{"protocolVersion":2,"runId":"integration-run","runAttempt":1,"sequence":1,"timestamp":"2026-09-30T08:00:00Z","type":"session.ready","sessionId":"session-1","mode":"fresh"}'
printf '%s\n' '{"protocolVersion":2,"runId":"integration-run","runAttempt":1,"sequence":2,"timestamp":"2026-09-30T08:00:01Z","type":"execution.started"}'
printf '%s\n' '{"auditVersion":1,"runId":"integration-run","runAttempt":1,"sequence":1,"timestamp":"2026-09-30T08:00:01Z","type":"tool.input","toolCallId":"tool-1","toolName":"shell","payload":{"text":"fixture input","truncated":false}}' >&3
# The test releases the process after startup status has been reconciled.
while [ ! -f "$FINISH_FILE" ]; do /bin/sleep 0.05; done
printf '%s\n' '{"protocolVersion":2,"runId":"integration-run","runAttempt":1,"sequence":3,"timestamp":"2026-09-30T08:00:02Z","type":"execution.finished","sessionId":"session-1","status":"completed"}'
