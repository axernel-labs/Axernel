# Axernel quickstart

Runs Axernel on one machine with Docker Compose: PostgreSQL, the Bifrost model gateway and the Axernel backend. Agent runs start sandbox containers on the same Docker daemon.

## Prerequisites

- Docker with Compose v2: Docker Desktop, OrbStack, or Docker Engine on Linux.
- An [OpenRouter](https://openrouter.ai) API key.

## 1. The images

Compose pulls the backend image. The Docker compute provider preloads the sandbox image when the backend starts. Both images support `linux/amd64` and `linux/arm64`.

| Image | What it is | Set in |
|---|---|---|
| `quay.io/axernel-labs/axernel` | Backend and web console | `deploy/compose.yaml` (override with `AXERNEL_VERSION` in `deploy/.env`) |
| `quay.io/axernel-labs/axernel-sb` | Sandbox with the supervisor and both runners | Pinned by digest in `deploy/config/environments.yaml` |

The default sandbox includes Pi and Strands. New agents use Pi unless you select Strands. Changing the harness creates a new agent version. Existing sessions keep their original version.

To install tools for one project, [create a custom environment](custom-environments.md). You can leave the platform image unchanged.

To run the backend from this checkout instead, add the build file to every `up`:

```sh
docker compose -f deploy/compose.yaml -f deploy/compose.build.yaml up -d --build
```

The [sandbox image workflow](https://github.com/axernel-labs/Axernel/actions/workflows/sandbox-image.yml) publishes development builds to Quay under `sha-<commit>` tags. These builds leave the default environment unchanged.

To rebuild the default sandbox from source, run the following commands from the repository root. Set `IMAGE` to a public repository you control.

```sh
IMAGE='<registry>/<name>'
TAG=sha-$(git rev-parse --short HEAD)
docker buildx build --platform linux/amd64,linux/arm64 -f images/sandbox/Dockerfile \
  -t "$IMAGE:$TAG" --push .
docker buildx imagetools inspect "$IMAGE:$TAG"
```

Each image keeps a tag of its own, because Quay removes images that no tag points to and the pinned digest would stop pulling.

A build for both architectures needs Docker Desktop's containerd image store, or a builder created with `docker buildx create --use`.

Put the digest (`Digest: sha256:…`) in `deploy/config/environments.yaml` and restart the backend: it saves a new version of the `default` environment. Agents keep the environment version they were saved with until you pick the environment again in the agent's form, and existing sandboxes keep their image until they are replaced. A backend newer than the sandbox image can send run fields the old supervisor rejects, so publish the image with backend changes that need it.

## 2. Set secrets

```sh
cp deploy/example.env deploy/.env
```

Fill in `deploy/.env`:

| Variable | Value |
|---|---|
| `DB_PASSWORD` | `openssl rand -hex 24` |
| `ENCRYPTION_KEY` | `openssl rand -hex 32` (must be 64 hex characters) |
| `JWT_SECRET` | `openssl rand -hex 32` |
| `BIFROST_ADMIN_PASSWORD` | `openssl rand -hex 24` |
| `AXERNEL_PUBLIC_URL` | Base URL people use to open Axernel. Set it to the public HTTPS address in production. Compose defaults to `http://127.0.0.1:8000` for local use. Hosted providers that fetch client metadata need a reachable HTTPS URL. For a provider with a pre-registered OAuth client, register `<AXERNEL_PUBLIC_URL>/api/oauth/callback` as its redirect URI. Include the scheme (`https://`): Bifrost ignores an invalid value and falls back to its own private address, which providers cannot reach. |
| `OPENROUTER_API_KEY` | Your OpenRouter key |
| `MODEL_PROVIDER_ALLOW_PRIVATE_NETWORK` | Optional, default `true`: model providers may use a private network address, such as a model server at `http://host.docker.internal:8000/v1`. Any organisation admin can then point a provider at an internal address, so set it to `false` on a shared deployment. It applies to providers synced after it changes: retire any provider already at a private address |
| `BIFROST_GATEWAY_URL` | Optional. Leave empty unless sandboxes run outside this machine (see [Run sandboxes on Modal](#run-sandboxes-on-modal)) |

Keep `ENCRYPTION_KEY`: stored secrets cannot be read without it.

## 3. Start

```sh
docker compose -f deploy/compose.yaml up -d
```

The backend migrates the database, then listens on `http://127.0.0.1:8000`. `GET /healthz` returns `200` while the process serves requests; `GET /readyz` returns `200` when the database answers and `503` otherwise. Neither needs a sign-in.

## 4. Create your organisation

```sh
docker compose -f deploy/compose.yaml exec backend \
  axernel organisation create --name Acme --admin-name "Ada Admin" --admin-email ada@example.com
```

It prints the organisation, the admin user, a generated admin password and a first project. The new admin's permissions reach the running backend within 30 seconds; until then some requests return `403`.

To see organisation IDs later:

```sh
docker compose -f deploy/compose.yaml exec backend axernel organisation list
```

## 5. Set a model spending limit (optional)

Without a limit, model spend is not capped. To cap it for the organisation:

```sh
docker compose -f deploy/compose.yaml exec backend \
  axernel organisation set-model-usage-policy --org <organisation id> --max-limit-usd 50 --reset-duration 30d
```

The gateway applies it within 30 seconds; new runs wait until then. Run it again to change the limit; spend so far is kept. Runs already in progress keep the limit they started with.

## 6. Sign in

Open `http://127.0.0.1:8000` and sign in with the admin email and the generated password. The web console is built into the backend image.

From a script, sign in with the API:

```sh
curl -c cookies.txt -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.com","password":"<generated password>"}' \
  http://127.0.0.1:8000/api/v1/auth/login

curl -b cookies.txt http://127.0.0.1:8000/api/v1/users/current/organisations
```

## What is configured

- At startup the backend reads `deploy/config/` to seed the `default` environment, the Docker compute provider and the OpenRouter models `deepseek-v4.1-flash` and `deepseek-v4.1-flash-1214`. The environment pins the sandbox image by digest. The Docker provider preloads environment images.
- Both models default to 65,536 output tokens per request. Set `modelSettings.maxOutputTokens` on an agent to override the default, up to 393,216 tokens.
- PostgreSQL holds two databases: `axernel` for the backend and `bifrost` for the gateway.
- Sandboxes join the `axernel-sandboxes` network with the backend and Bifrost. PostgreSQL is not on it.
- Only the backend is published, on `127.0.0.1:8000`.

## Other Docker setups

- **Colima, rootless Docker or Podman:** the Docker socket is not at `/var/run/docker.sock`. Change the socket mount in `compose.yaml` and `host` in `config/compute-providers.yaml`.
- **Backend outside Compose:** remove `network` from `config/compute-providers.yaml`, so sandboxes publish their ports on `127.0.0.1`.

## Run sandboxes on Modal

Sessions can run their sandboxes on [Modal](https://modal.com) instead of the local Docker daemon. The backend, PostgreSQL and Bifrost stay in Compose.

### What you need

- A Modal account and an API token (`modal token new`, or the API tokens page in your Modal settings). You need the token ID and token secret.
- A Modal app name, for example `axernel`. Modal creates the app on first use.
- A Modal environment name, if your workspace has more than one (default: `main`).

### 1. Publish the sandbox image

The `default` environment's image already works on Modal. To use your own build, push it to a **public** repository (private registries are not supported yet); Modal needs `linux/amd64`:

```sh
docker build --platform linux/amd64 -f images/sandbox/Dockerfile -t <registry>/<name>:<tag> .
docker push <registry>/<name>:<tag>
```

Push again whenever you update the repository. `docker push` ends with the image's digest (`digest: sha256:…`).
Use the image by that digest, `<registry>/<name>@sha256:…`, in the environment. Modal caches an image by its tag, so after you push again under the same tag, new sandboxes can keep running the old image.

### 2. Make the model gateway reachable

Sandboxes on Modal call the model gateway over the internet. Set `BIFROST_GATEWAY_URL` in `deploy/.env` to a public URL that reaches Bifrost (port 8080 in Compose), then restart:

```sh
docker compose -f deploy/compose.yaml up -d
```

For a quick test from your machine, a temporary tunnel works:

```sh
docker run -d --name axernel-tunnel --network axernel_default \
  cloudflare/cloudflared:latest tunnel --no-autoupdate --url http://bifrost:8080
docker logs axernel-tunnel 2>&1 | grep trycloudflare.com
```

Model and MCP calls through the gateway need a run's virtual key, but the URL also exposes Bifrost's admin interface behind `BIFROST_ADMIN_PASSWORD`. Remove the tunnel when you are done (`docker rm -f axernel-tunnel`).

### 3. Create the Modal provider

```sh
curl -b cookies.txt -H 'Content-Type: application/json' \
  -d '{
        "name": "modal",
        "type": "modal",
        "configuration": {"modal": {"appName": "axernel", "environment": "main"}},
        "preloadImages": true,
        "credentials": {"tokenId": "<token id>", "tokenSecret": "<token secret>"}
      }' \
  http://127.0.0.1:8000/api/v1/organisations/<organisation id>/compute-providers
```

Set `environment` explicitly. If it is empty, the Modal client falls back to `MODAL_ENVIRONMENT` or `~/.modal.toml` on the backend host.

To change the token later, for example to rotate it, replace it in place:

```sh
curl -b cookies.txt -X PUT -H 'Content-Type: application/json' \
  -d '{"credentials": {"tokenId": "<token id>", "tokenSecret": "<token secret>"}}' \
  http://127.0.0.1:8000/api/v1/organisations/<organisation id>/compute-providers/<modal provider id>/credentials
```

Use a token from the same Modal workspace, and revoke the old one only after this succeeds. The backend checks the token with Modal before saving it, and running sandboxes keep running.

For a Modal provider seeded in `deploy/config/compute-providers.yaml`, change the token in `deploy/.env` (in the variables named under `credentialEnvironmentVariables`) and run `docker compose -f deploy/compose.yaml up -d`. The backend checks a changed token when it starts, and does not start if Modal refuses it or cannot be reached.

`preloadImages` has Modal build each environment's image when the environment is saved, so the first session does not wait for the build (about a minute for the sandbox image).

### 4. Use it

Create a project environment with the pushed image, by digest:

```sh
curl -b cookies.txt -H 'Content-Type: application/json' \
  -d '{"name": "modal", "spec": {"image": "<registry>/<name>@sha256:<digest>", "resources": {"cpu": 1, "memoryMiB": 1024}}}' \
  http://127.0.0.1:8000/api/v1/projects/<project id>/environments
```

After pushing a new image, save a new version of the environment with the new digest.

Agents that use this environment run on Modal when their session is created with `"computeProviderId": "<modal provider id>"`.

### Limits and defaults

- `maxLifetimeMinutes` is at most 1440 (Modal's 24-hour limit). Without it, sandboxes run for up to 24 hours.
- `idleTimeoutMinutes` defaults to 10 for Modal providers, because an idle sandbox keeps billing. `0` turns idle deletion off. A session can override it with `computeIdleTimeoutMinutes`.
- CPU and memory from the environment are hard limits, as on Docker.
- A session resumed on a new sandbox (after idle deletion or the lifetime limit) takes about 20 seconds longer to start than on Docker.

### Stopping

`docker compose down` does not stop sandboxes on Modal. Close open sessions first, or stop the sandboxes in the Modal dashboard. Sandboxes also stop at their idle timeout or lifetime limit.

## Stop

```sh
docker compose -f deploy/compose.yaml down      # keep data
docker compose -f deploy/compose.yaml down -v   # delete data
```
