
# ==========================================
# Stage 1 - Build da aplicacao Go
# ==========================================

FROM golang:1.27.4-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/ips \
    ./cmd/ips


# ==========================================
# Stage 2 - Imagem final do IPS
# ==========================================

FROM debian:bookworm-slim

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        iproute2 \
        nftables \
        iputils-ping \
        tcpdump \
        procps \
        ca-certificates && \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder /out/ips /usr/local/bin/ips

WORKDIR /opt/go-ips

CMD ["sleep", "infinity"]
