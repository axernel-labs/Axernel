FROM --platform=$BUILDPLATFORM node:22-bookworm-slim AS web-builder
WORKDIR /src
RUN corepack enable
COPY config/openapi.yaml ./config/openapi.yaml
COPY supervisor/openapi.yaml ./supervisor/openapi.yaml
COPY frontend ./frontend
WORKDIR /src/frontend
RUN pnpm install --frozen-lockfile \
    && pnpm --filter @axernel/web run generate:api \
    && pnpm --filter @axernel/web exec vite build

FROM --platform=$BUILDPLATFORM golang:1.27.1-bookworm AS builder
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum go.work go.work.sum ./
COPY sdk/go/go.mod sdk/go/go.sum ./sdk/go/
RUN go mod download
COPY apis ./apis
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
COPY pkg ./pkg
COPY sdk ./sdk
COPY supervisor ./supervisor
COPY --from=web-builder /src/pkg/web/dist ./pkg/web/dist
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -o /out/axernel ./cmd/axernel

FROM debian:bookworm-slim
LABEL org.opencontainers.image.source="https://github.com/axernel-labs/Axernel" \
      org.opencontainers.image.licenses="Apache-2.0"
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/axernel /usr/local/bin/axernel
EXPOSE 8000
CMD ["axernel", "serve"]
