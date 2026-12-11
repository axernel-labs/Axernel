# 4. The instruction is copied into run metadata

Status: retired. The backend now returns `input` on a run, so the metadata copy is not needed. Accepted 2026-09-18; text kept as it was decided.

## Context

`GET run` returns status, answer, error and usage but not `input.data`. Without it a reopened task shows answers with no questions. The guide suggests an application-owned index; there is no backend.

## Decision

At submission Axernel writes `metadata.axernel = { instruction, title }` on the run and `metadata.axernel = { title }` on the session. Metadata is caller-owned correlation data, never model input. The draft is also kept in browser storage until submission succeeds.

## Consequences

Any device with the token sees the same conversation. Instructions count against the 256 KiB request limit twice; large instructions are truncated in metadata with a marker. If the platform later returns input, the mapper reads that first.
