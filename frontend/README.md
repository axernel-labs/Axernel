# Axernel UI

The web console for Axernel, the agent execution platform: sign in, pick an organisation and project, configure models, environments and agents, start sessions, watch runs work live, read results and artifacts, and administer members, secrets, files, skill bundles, MCP connections and compute providers.

pnpm runs through corepack (no global pnpm needed):

```
corepack pnpm install
corepack pnpm dev                                # app on http://localhost:5173, /api proxied to the backend
VITE_PREVIEW=true corepack pnpm dev              # app on mocked data, no backend
corepack pnpm --filter @axernel/web storybook    # design system and screen states
corepack pnpm test:run
```

The backend is this repository's Go server on `http://127.0.0.1:8000` (the Compose quickstart, or `make serve` at the repository root); point the proxy elsewhere with `VITE_API_TARGET`. For production, `make frontend` at the repository root builds the app into `pkg/web/dist`, which the Go server embeds and serves.

Read `AGENTS.md` before changing anything; `.agents/refs/UBIQUITOUS_LANGUAGE.md` for the words.
