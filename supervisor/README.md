# Supervisor API

`openapi.yaml` defines the backend-facing HTTP contract. Run `make generate-supervisor-api`
from the repository root to regenerate the Go models and client in `apis/supervisor/`.
The generated directory contains no hand-written files.

The generated client handles JSON requests and responses. OpenAPI Generator v6 reads
`text/event-stream` and checkpoint downloads completely before returning, so its
event, audit, and checkpoint methods are not suitable for live streaming or large
bundles. Those transports need a separate streaming client.
