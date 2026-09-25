FROM python:3.13-slim-bookworm AS builder

WORKDIR /src
RUN apt-get update && apt-get install -y --no-install-recommends binutils \
    && rm -rf /var/lib/apt/lists/*
RUN pip install --no-cache-dir uv
COPY pyproject.toml uv.lock README.md ./
COPY src ./src
COPY scripts ./scripts
RUN uv sync --frozen --no-dev --group build && ./scripts/build-executable.sh

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /src/dist/axernel-strands-runner /opt/axernel/strands-runner
COPY --from=agentruntime /agent-runtime /opt/axernel/agent-runtime
RUN /opt/axernel/agent-runtime version >/dev/null
ENTRYPOINT ["/opt/axernel/strands-runner"]
