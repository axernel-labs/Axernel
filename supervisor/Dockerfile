FROM --platform=$BUILDPLATFORM golang:1.27.1-bookworm AS supervisor-builder
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY internal ./internal
COPY apis/supervisor ./apis/supervisor
COPY supervisor ./supervisor
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -o /out/supervisor ./supervisor/cmd/supervisor

FROM python:3.13-slim-bookworm AS runner-builder
WORKDIR /src
RUN apt-get update && apt-get install -y --no-install-recommends binutils \
    && rm -rf /var/lib/apt/lists/*
RUN pip install --no-cache-dir uv
COPY runners/strands-python/pyproject.toml runners/strands-python/uv.lock runners/strands-python/README.md ./
COPY runners/strands-python/src ./src
COPY runners/strands-python/scripts/build-executable.sh ./scripts/build-executable.sh
RUN uv sync --frozen --no-dev --group build && ./scripts/build-executable.sh

FROM node:22.19.0-bookworm-slim AS pi-builder
WORKDIR /src
COPY runners/pi-typescript/package.json runners/pi-typescript/pnpm-lock.yaml ./
RUN corepack pnpm install --frozen-lockfile --ignore-scripts
COPY runners/pi-typescript/tsconfig.json ./
COPY runners/pi-typescript/src ./src
RUN corepack pnpm test \
    && find dist -name '*.test.js' -delete \
    && corepack pnpm prune --prod --ignore-scripts

FROM debian:bookworm-slim AS runtime
LABEL org.opencontainers.image.source="https://github.com/axernel-labs/Axernel" \
      org.opencontainers.image.licenses="Apache-2.0"
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates util-linux \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 runner \
    && useradd --uid 10001 --gid runner --home-dir /workspace --no-create-home --shell /usr/sbin/nologin runner \
    && install -d -m 0755 /axernel/bin /axernel/state \
    && install -d -m 0700 /axernel/state/supervisor /axernel/skill-bundles \
    && install -d -o runner -g runner -m 0700 /axernel/state/sessions \
    && install -d -o runner -g runner -m 0755 /workspace
COPY --from=supervisor-builder /out/supervisor /axernel/bin/supervisor
WORKDIR /workspace
EXPOSE 8080
ENTRYPOINT ["/axernel/bin/supervisor", "serve"]
CMD ["--listen-address=0.0.0.0:8080", \
     "--runner-listen-address=127.0.0.1:8081", \
     "--supervisor-url=http://127.0.0.1:8081", \
     "--database-path=/axernel/state/supervisor/supervisor.sqlite", \
     "--working-directory=/workspace", \
     "--session-directory=/axernel/state/sessions", \
     "--artifact-directory=/workspace/artifacts"]

FROM runtime AS pi

COPY --from=pi-builder /usr/local/bin/node /axernel/bin/node
COPY --from=pi-builder /src/node_modules /axernel/pi/node_modules
COPY --from=pi-builder /src/dist /axernel/pi/dist
COPY --from=pi-builder /src/package.json /axernel/pi/

RUN printf '%s\n' '#!/bin/sh' \
    'exec /axernel/bin/node /axernel/pi/dist/main.js' \
    > /axernel/bin/pi-runner \
    && chmod 755 /axernel/bin/pi-runner \
    && /axernel/bin/node --version

FROM runtime AS strands
COPY --from=runner-builder /src/dist/axernel-strands-runner /axernel/runner
RUN ln -s /axernel/runner/axernel-strands-runner /axernel/bin/strands-runner

FROM strands AS sandbox

COPY --from=pi /axernel/bin/node /axernel/bin/node
COPY --from=pi /axernel/bin/pi-runner /axernel/bin/pi-runner
COPY --from=pi /axernel/pi /axernel/pi
