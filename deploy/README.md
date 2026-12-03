# Axernel quickstart

Runs Axernel on one machine with Docker Compose: PostgreSQL, the Bifrost model gateway and the Axernel backend. Agent runs start sandbox containers on the same Docker daemon.

## Prerequisites

- Docker with Compose v2: Docker Desktop, OrbStack, or Docker Engine on Linux.
- An [OpenRouter](https://openrouter.ai) API key.

## 1. Build the sandbox image

Agent runs use this image. From the repository root:

```sh
docker build -f supervisor/Dockerfile -t axernel-sandbox:local .
```

Rebuild it whenever you update the repository. `docker compose up --build` rebuilds only the backend, and a backend newer than the sandbox image can send run fields the old supervisor rejects. Existing sandboxes keep their image until they are replaced.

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
| `OPENROUTER_API_KEY` | Your OpenRouter key |

Keep `ENCRYPTION_KEY`: stored secrets cannot be read without it.

## 3. Start

```sh
docker compose -f deploy/compose.yaml up -d --build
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

```sh
curl -c cookies.txt -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.com","password":"<generated password>"}' \
  http://127.0.0.1:8000/api/v1/auth/login

curl -b cookies.txt http://127.0.0.1:8000/api/v1/users/current/organisations
```

## What is configured

- `deploy/config/` seeds the platform at backend start: the `default` environment (`axernel-sandbox:local`), the Docker compute provider and the OpenRouter model `deepseek/deepseek-v4.1-flash`.
- PostgreSQL holds two databases: `axernel` for the backend and `bifrost` for the gateway.
- Sandboxes join the `axernel-sandboxes` network with the backend and Bifrost. PostgreSQL is not on it.
- Only the backend is published, on `127.0.0.1:8000`.

## Other Docker setups

- **Colima, rootless Docker or Podman:** the Docker socket is not at `/var/run/docker.sock`. Change the socket mount in `compose.yaml` and `host` in `config/compute-providers.yaml`.
- **Backend outside Compose:** remove `network` from `config/compute-providers.yaml`, so sandboxes publish their ports on `127.0.0.1`.

## Stop

```sh
docker compose -f deploy/compose.yaml down      # keep data
docker compose -f deploy/compose.yaml down -v   # delete data
```
