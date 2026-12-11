# 3. Sign up and sign in are mock-backed

Status: superseded by 0008 (`0008-same-origin-cookie-auth.md`). Accepted 2026-09-18; text kept as it was decided.

## Context

The owner wants sign up and sign in screens. The platform has no such endpoints and there is no backend (ADR 1).

## Decision

Sign up, sign in and sign out are real screens with real validation, served by MSW handlers in both the mock runtime and Storybook. An account is stored in browser storage. The platform token is separate and lives in Settings > Connection.

## Consequences

The screens, forms and account gate are ready for a backend and get one by swapping handlers. Until then the account protects nothing; the platform token is the only real credential, and the app says so on the Connection tab.
