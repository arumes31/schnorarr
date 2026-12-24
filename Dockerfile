# syntax=docker/dockerfile:1

# Build Stage
FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS builder
WORKDIR /app

# Copy dependency files first for better layer caching
COPY go.mod .
COPY go.sum .
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source code
COPY cmd/ cmd/
COPY internal/ internal/

# Build with CGO disabled for faster compilation and static binary
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -ldflags="-w -s" -o monitor ./cmd/monitor

# Final Stage
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

# Install necessary packages
RUN apk add --no-cache \
    'busybox>=1.38.0-r13' \
    'busybox-binsh>=1.38.0-r13' \
    'ssl_client>=1.38.0-r13' \
    rsync \
    inotify-tools \
    tailscale \
    bash \
    ca-certificates \
    iptables \
    ip6tables \
    'shadow>=4.20.5-r0' \
    coreutils

# Create data and config directories
RUN mkdir -p /data /config /scripts

# Copy Monitor Binary
COPY --from=builder /app/monitor /usr/local/bin/monitor

# Set up scripts
# Set up scripts
COPY scripts/ /scripts/
RUN apk add --no-cache dos2unix && \
    dos2unix /scripts/*.sh /scripts/*.filter && \
    chmod +x /scripts/*.sh

# Intercept rsync for dashboard logging
RUN mv /usr/bin/rsync /usr/bin/rsync.real && \
    cp /scripts/rsync-wrapper.sh /usr/bin/rsync && \
    chmod +x /usr/bin/rsync

# Environment variables
ENV MODE=sender
ENV SOURCE_DIR=/data
ENV DEST_HOST=receiver
ENV DEST_MODULE=video-sync
ENV TAILSCALE_AUTHKEY=""
ENV TS_HOSTNAME=""
ENV TAILSCALE_UP_ARGS=""
ENV RSYNC_USER=""
ENV RSYNC_PASSWORD=""
ENV BWLIMIT_MBPS=""
# Dashboard auth stays on unless the operator explicitly sets AUTH_ENABLED=false.
# ADMIN_PASS is intentionally not baked in: when unset, a temporary password is
# generated and written to an owner-only file in /config, not logged.
ENV ADMIN_USER="admin"

ENTRYPOINT ["/scripts/entrypoint.sh"]
