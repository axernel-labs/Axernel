FROM golang:1.27.1-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY apis ./apis
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
COPY pkg ./pkg
COPY supervisor ./supervisor
RUN CGO_ENABLED=0 go build -trimpath -o /out/axernel ./cmd

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/axernel /usr/local/bin/axernel
EXPOSE 8000
CMD ["axernel", "serve"]
