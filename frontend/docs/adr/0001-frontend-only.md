# 1. Frontend only, no application backend

Status: superseded by 0008 (`0008-same-origin-cookie-auth.md`). Accepted 2026-09-18; text kept as it was decided.

## Context

The Agent Execution API accepts a bearer token or a JWT cookie and exposes agents, templates, sessions, runs and events with list endpoints. It has no sign up, sign in or key management. The consumption guide recommends a same-origin proxy that holds credentials.

## Decision

Axernel ships as a static Vite app. In development the Vite server proxies `/api` to the platform. The platform token is entered once in Settings and kept in browser storage. No NestJS, no database.

## Consequences

Production needs a same-origin deploy next to the platform or CORS on the platform. Multi-user accounts, key management and shared per-user history are not possible until a backend exists; sign in and sign up are mock-backed screens (ADR 3). Adding a backend later means moving the token and the mock handlers behind it; the app's `src/api/` boundary already isolates that.
