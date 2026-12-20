# 11. The console is for setting up and running agents

Status: accepted, 2026-12-16. Amends ADR 10 on one screen word.

## Context

Most runs are started by a customer's own code through the SDK. People open the console to set agents up, try them, and find out why something failed. The earlier screens gave every API resource an equal place and started from a list of sessions.

## Decision

- **Home** replaces Overview. It shows what is set up, the agents run last, what failed, and the code that runs an agent.
- **Running an agent from the console is its own screen** (`/run`), with the result or the equivalent code beside the form. A session needs a saved agent version, so "Save and run" in the agent editor saves a version first.
- **The sidebar is grouped by scope**: the project's screens, then the organisation's. Projects, model providers, compute and members are tabs of two settings pages.
- **A skill bundle is called a Skill on screen.** The API, the code and the generated types keep `SkillBundle`.
- **A session page separates the answer from the work.** The main column holds each run's input and answer. The panel holds one run's steps, or the session's facts. The next input stays a one-line bar until it is asked for.
- **An agent can be edited three ways**: Simple, Advanced and YAML, all over one draft.
- **Two page shapes** and their measurements are in `.agents/docs/DESIGN.md` (§12).

## Consequences

Old addresses (`/overview`, `/test`, `/sessions/new`, `/skill-bundles`, `/projects`, `/model-providers`, `/compute-providers`, `/organisation/members`) redirect to the screen that replaced them, so saved links keep working.
