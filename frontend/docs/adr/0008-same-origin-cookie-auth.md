# 8. Same-origin cookie auth against the Axernel backend

Status: accepted, 2026-09-19. Supersedes ADR 1 and ADR 3.

## Context

The Axernel backend has real sign up, sign in and sign out. It sets the access token and the refresh token as HttpOnly cookies, sends no CORS headers, and rotates the refresh token on every refresh. The signed in user is read from `/users/current`. A browser on another origin cannot call it, and script can never read the tokens.

## Decision

The app and `/api` are served from one origin. In development the Vite server proxies `/api` to `VITE_API_TARGET`, default `http://127.0.0.1:8000`. Every request uses `credentials: "include"`. A 401 triggers one refresh, shared by all requests in flight, and then each failed request is replayed once. If the refresh fails the account is signed out. No token and no platform address is kept in browser storage, and there is no setting for either.

## Consequences

Production must serve the app and the API from one origin, behind a reverse proxy. The app never sees a token, so there is nothing for script to leak and no Connection screen. Because refresh rotates, two concurrent refreshes would revoke each other; the single flight in `src/api/client.ts` is what prevents that. Sign in and sign up are real screens, and the preview handlers in `src/preview/` only stand in for the backend in Storybook, tests and `VITE_PREVIEW=true pnpm dev`.
