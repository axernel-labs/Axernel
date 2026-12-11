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

FROM debian:bookworm-slim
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
COPY --from=runner-builder /src/dist/axernel-strands-runner /axernel/runner
RUN ln -s /axernel/runner/axernel-strands-runner /axernel/bin/strands-runner
WORKDIR /workspace
EXPOSE 8080
ENTRYPOINT ["/axernel/bin/supervisor", "serve"]
CMD ["--listen-address=0.0.0.0:8080", \
     "--runner-listen-address=127.0.0.1:8081", \
     "--supervisor-url=http://127.0.0.1:8081", \
     "--database-path=/axernel/state/supervisor/supervisor.sqlite", \
     "--runner-executable=/axernel/bin/strands-runner", \
     "--working-directory=/workspace", \
     "--session-directory=/axernel/state/sessions", \
     "--artifact-directory=/workspace/artifacts"]
