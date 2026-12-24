<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
  <img src=".github/assets/banner-light.svg" width="100%" alt="Schnorarr: Sync media libraries and preview changes before sending.">
</picture>

[![Go CI](https://github.com/arumes31/schnorarr/actions/workflows/ci.yml/badge.svg)](https://github.com/arumes31/schnorarr/actions/workflows/ci.yml)
[![CodeQL](https://github.com/arumes31/schnorarr/actions/workflows/codeql.yml/badge.svg)](https://github.com/arumes31/schnorarr/actions/workflows/codeql.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/arumes31/schnorarr)](https://goreportcard.com/report/github.com/arumes31/schnorarr)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Image](https://github.com/arumes31/schnorarr/actions/workflows/docker.yml/badge.svg)](https://github.com/arumes31/schnorarr/pkgs/container/schnorarr)

**[Getting started](#-getting-started)** · **[Architecture](docs/reference.md#-project-architecture)** · **[Configuration](docs/reference.md#-configuration)** · **[Security](docs/reference.md#-security)**

</div>

**Schnorarr** keeps media libraries in sync across servers. A **sender** scans your
folders, works out what changed and pushes it with rsync to a **receiver**. A live
dashboard shows every transfer, and the sync rules are built so a missing mount or a
deleted folder never wipes out your remote library.

## ✨ Key features

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/features-dark.svg">
  <img src=".github/assets/features-light.svg" width="100%" alt="Schnorarr: Sender, Receiver, Dry run, Mount checks, Sync rules, Transfer status">
</picture>

- **Safe by default.** Top-level folders that exist only on the receiver are kept as
  archives, and directories are never deleted, only files.
- **Storage checks.** A shared token file must be present in both folders before
  each copy, so an unmounted SMB share never looks like an empty library.
- **Preview first.** A dry run lists what would change before anything runs.
- **Live dashboard.** WebSocket updates for speed, ETA, per-file progress, speed and
  latency charts, and a filterable log terminal. Five colour themes.
- **Up to 10 sync engines** (sender → receiver pairs) with a shared bandwidth limit
  and quiet hours.
- **Alerts** to Discord or Telegram when a sync finishes or fails.
- **Optional Tailscale** mesh VPN built in, so you don't need port forwarding.


## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/how-it-works-dark.svg">
  <img src=".github/assets/how-it-works-light.svg" width="100%" alt="Schnorarr: Check storage, Compare files, Transfer by rsync">
</picture>

## 🚀 Getting started

Run one container on each side, with the same `RSYNC_PASSWORD` on both. The examples use the published `:main` image (Linux `amd64`). Pin a checked digest for a reproducible installation; do not assume there is a `:latest` alias.

<details open>
<summary><b>Sender</b> (<code>docker-compose.yml</code>)</summary>

```yaml
services:
  schnorarr-sender:
    image: ghcr.io/arumes31/schnorarr:main
    container_name: schnorarr-sender
    ports:
      - "8080:8080"
    volumes:
      - ./config:/config
      - ./tailscale-state:/var/lib/tailscale
      - /mnt/media/movies:/source/movies:ro
    environment:
      - MODE=sender
      - DEST_HOST=receiver-ip-or-hostname
      - DEST_MODULE=video-sync # module name in the image's rsyncd.conf
      - SYNC_1_SOURCE=/source/movies
      - SYNC_1_TARGET=movies
      - SYNC_1_RULE=series
      - BWLIMIT_MBPS=100
      - RSYNC_USER=syncuser
      - RSYNC_PASSWORD=change-me-to-a-long-random-secret # must match the receiver
      - ADMIN_PASS=change-me-to-a-long-passphrase # dashboard login (user: admin)
      - DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/...
      # - TAILSCALE_AUTHKEY=tskey-auth-xxxx
      # - TAILSCALE_UP_ARGS=--accept-routes
    restart: unless-stopped
```

</details>

<details open>
<summary><b>Receiver</b> (<code>docker-compose.yml</code>)</summary>

```yaml
services:
  schnorarr-receiver:
    image: ghcr.io/arumes31/schnorarr:main
    container_name: schnorarr-receiver
    ports:
      - "8080:8080"
      - "873:873"
    environment:
      - MODE=receiver
      - RSYNC_USER=syncuser
      - RSYNC_PASSWORD=change-me-to-a-long-random-secret # must match the sender
      - ADMIN_PASS=change-me-to-a-long-passphrase
      # - RSYNC_HOSTS_ALLOW=100.64.0.0/10 # restrict rsync to the sender / tailnet
      # - TAILSCALE_AUTHKEY=tskey-auth-xxxx
      # - TAILSCALE_UP_ARGS=--accept-routes
    volumes:
      - /mnt/storage/media:/data # rsync module root
      - ./tailscale-state:/var/lib/tailscale
    restart: unless-stopped
```

</details>

Then:

1. Open the dashboard at `http://<sender>:8080` (user `admin`).
2. Put each engine's **shared token** file in its source and destination folder
   (see [Storage readiness](docs/reference.md#-storage-readiness)). Until then the engine shows **STORAGE WAIT**.
3. Preview the first sync, then let it run.

<details>
<summary>Build from source</summary>

```bash
git clone https://github.com/arumes31/schnorarr.git
cd schnorarr
go build -o schnorarr ./cmd/monitor
./schnorarr
```

</details>

## Documentation

- [Storage readiness and sync rules](docs/reference.md#-storage-readiness)
- [Configuration and security](docs/reference.md#-configuration)
- [API, development, tests and troubleshooting](docs/reference.md#-api-reference)

## License

[MIT](LICENSE).
