[Back to Schnorarr](../README.md)

<div align="center">

<img src="../assets/readme/hero.svg?v=2" width="100%" alt="Schnorarr: a sender folder syncs to a receiver folder over rsync, with a storage-token check before each copy, protected archives and dry-run previews">

[![Go CI](https://github.com/arumes31/schnorarr/actions/workflows/ci.yml/badge.svg)](https://github.com/arumes31/schnorarr/actions/workflows/ci.yml)
[![CodeQL](https://github.com/arumes31/schnorarr/actions/workflows/codeql.yml/badge.svg)](https://github.com/arumes31/schnorarr/actions/workflows/codeql.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/arumes31/schnorarr)](https://goreportcard.com/report/github.com/arumes31/schnorarr)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Image](https://github.com/arumes31/schnorarr/actions/workflows/docker.yml/badge.svg)](https://github.com/arumes31/schnorarr/pkgs/container/schnorarr)

**[Getting started](#-getting-started)** · **[Architecture](#-project-architecture)** · **[Configuration](#-configuration)** · **[Security](#-security)** · **[API](#-api-reference)** · **[Development](#-development-workflow)**

</div>

**Schnorarr** keeps media libraries in sync across servers. A **sender** scans your
folders, works out what changed and pushes it with rsync to a **receiver**. A live
dashboard shows every transfer, and the sync rules are built so a missing mount or a
deleted folder never wipes out your remote library.

## ✨ Key features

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

## 🧰 Technology stack

| Layer | Technology |
| :--- | :--- |
| Language | Go 1.27.5, one static binary (`CGO_ENABLED=0`) |
| Storage | SQLite through `modernc.org/sqlite` 1.62 (pure Go), embedded SQL migrations |
| Live updates | `gorilla/websocket` 1.5.4, `fsnotify` 1.10 for file watching |
| Frontend | Server-rendered `html/template`, vanilla JS and CSS embedded in the binary. No CDN, no third-party scripts or fonts |
| Transfer | rsync (daemon on the receiver, client on the sender) |
| Image | Alpine 3.24, optional built-in Tailscale |
| CI | golangci-lint, `go test`, govulncheck, CodeQL, gitleaks, dependency review |

## 🧭 Project architecture

One image runs in two modes. The sender owns all decisions; the receiver only answers
authenticated questions and accepts rsync writes.

```mermaid
graph LR
    subgraph "Local site (sender)"
        A[Media source] --> B[Sync engine]
        B --> C[Dashboard :8080]
    end
    subgraph "Remote site (receiver)"
        D[rsync daemon :873] --> E[Media storage]
        F[Engine API :8080]
    end
    B -- "data" --> D
    B -- "manifest / stat / delete / health" --> F
```

| Role | Does | Ports |
| :--- | :--- | :--- |
| 📤 **Sender** | Scans local folders, diffs against the receiver, pushes files, serves the dashboard. Go, SQLite, WebSockets. | `8080` |
| 📥 **Receiver** | Passive target: rsync daemon plus an authenticated API for manifests, stats and deletes. | `873`, `8080` |

The final rsync path is `DEST_HOST::DEST_MODULE/SYNC_N_TARGET`:

| Variable | Example | Result |
| :--- | :--- | :--- |
| `DEST_HOST` | `192.168.1.50` | `192.168.1.50::…` |
| `DEST_MODULE` | `video-sync` | `192.168.1.50::video-sync/…` |
| `SYNC_1_TARGET` | `movies` | `192.168.1.50::video-sync/movies` |
| `SYNC_2_TARGET` | `series/anime` | `192.168.1.50::video-sync/series/anime` |

> [!TIP]
> The image's rsync module is `video-sync`, rooted at `/data` on the receiver. Mount your storage there and keep `DEST_MODULE=video-sync`.

## 🚀 Getting started

Run one container on each side, with the same `RSYNC_PASSWORD` on both. The examples use the published `:main` image. Pin a checked digest for a reproducible installation; do not assume there is a `:latest` alias.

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
   (see [Storage readiness](#-storage-readiness)). Until then the engine shows **STORAGE WAIT**.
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

## 🗂️ Project structure

```text
cmd/monitor/            entry point (also `--check-storage` for the rsync hook)
internal/app/           HTTP server wiring, receiver engine API, sender services
internal/sync/          sync engine: scan, manifest diff, plan, rsync transfer, bandwidth
internal/storage/       shared-token storage readiness checks
internal/monitor/
  handlers/             dashboard routes, login/session, security headers
  database/             SQLite history, settings, traffic + migrations/
  config/ scheduler/    saved settings, quiet hours
  notification/         Discord and Telegram alerts
  websocket/ health/ tailer/ poller/ watchdog/
internal/ui/web/        embedded templates and static JS/CSS
scripts/                container entrypoint, rsync wrapper and daemon config, UI tests
.github/workflows/      CI, CodeQL, gitleaks, image build and release
```

## 🔄 Sync rules

Whatever the rule name (`standard`, `series`, `flat`), the engine applies the same
safety logic:

1. **Updates and additions.** A file is copied when it is new, newer or a different size.
2. **Protected archives.** A **top-level directory** that exists on the receiver but
   not on the sender is ignored.
   *Example:* you delete `/source/movies/Matrix_Trilogy` locally to save space. The
   receiver copy stays.
3. **Normal deletions.** If a directory exists on both sides and a file inside it is
   deleted on the sender, it is deleted on the receiver.
   *Example:* deleting `movie.nfo` in `/source/movies/Avatar/` removes it remotely too.
4. **No directory deletes.** The engine never deletes directories, so a recursive
   accident can't happen. Empty directories may stay on the receiver.

## 💾 Storage readiness

Each engine has a **Shared token** button. Its popup shows a persistent token, the
source and destination folders, and **Copy token** / **Download token file** controls.
No storage environment variables are needed.

1. Open **Shared token** on the engine.
2. Download `.schnorarr-shared-token`, or create a plain text file with exactly that
   name and paste only the token into it. A trailing newline is fine; don't add `.txt`.
3. Put the same file directly in the engine's **source folder** and **destination
   folder** on their shares. A movies engine needs it inside each movies folder, not
   just the share root.

Schnorarr never creates these files itself: that could make an unmounted local
directory look valid. Token files and temporary probes are excluded from sync and
protected from deletion.

<details>
<summary>How the checks work</summary>

- Engines wait for their token files at startup. Once an update is found, storage is
  checked right before each new copy, after waiting for a transfer slot, and before
  retries. Renames, deletions and directory creation are guarded too.
- The sender checks read access. The destination also does a temporary
  write/flush/remove probe. The receiver remembers verified folder/token pairs in
  `/config/storage-tokens.json`, checks known folders at startup, and uses those
  tokens to guard each rsync transfer independently.
- A failed check stops the current plan. Pending work retries on `POLL_INTERVAL` and
  rescans after recovery; storage failures don't trigger the one-hour per-file retry
  delay. A failed destination scan aborts previews and syncs instead of treating the
  destination as empty.
- There is no Docker healthcheck or idle storage probe. `/health` is a liveness
  endpoint. `/api/storage-ready` checks one folder on demand, with the expected token
  sent in a header. The rsync hook runs `monitor --check-storage` without opening the
  database.
- A probe has a five-second caller deadline; an SMB kernel call may take longer to
  unwind, and only one probe runs at a time. Checks gate new work, not a transfer
  already running, and can't make the check and the following file operation atomic.
  A sender marker read can be served from the SMB client cache.
- Tokens survive restarts in the sender's `/config/history.db`. Keep the config
  volume: replacing it generates new tokens and you must update the folder files.
  Sender and receiver must both run a version with this feature.

**Upgrading:** this replaces `.schnorarr-share-id` and the old `STORAGE_N_PATH` /
`STORAGE_N_ID` variables. Old markers no longer pass; use the token from the engine
popup in the new filename.

</details>

## 📊 Dashboard

- **Engine status first.** Storage-blocked and active engines appear first; **Needs
  attention** filters engines blocked by storage or waiting for review. A storage
  failure shows the source/destination error, the last check and token help.
- **Current transfers.** Per-engine progress, speed, elapsed time and speed history,
  with global speed and the live effective bandwidth limit above. An animated packet
  moves from source to destination during transfers.
- **Policy controls.** The active mode and deletion/conflict policy sit beside the
  global controls. Turning on automatic sync, automatic deletion approval or sender
  override asks you to review its scope first.
- **Bandwidth & quiet hours**, **Traffic history & charts** (totals, speed and
  receiver latency, largest transfers in 24 h), **Log tools** and **Sync help**.
- **Accessibility.** Dialogs work with the keyboard and Escape. Single-letter
  sync/pause shortcuts were removed to avoid accidents. Reduced-motion settings turn
  off decorative movement. The connection indicator shows when you're looking at
  last-known data during a reconnect. A failed preview shows a retry button, and
  execution stays disabled until a current preview loads.

## 🔧 Configuration

### General

| Variable | Description | Default |
| :--- | :--- | :--- |
| `MODE` | `sender` or `receiver` | `sender` |
| `AUTH_ENABLED` | Dashboard login. Only the literal `false` disables it | `true` |
| `ADMIN_USER` / `ADMIN_PASS` | Dashboard credentials. If `ADMIN_PASS` is unset (or the old default `schnorarr`), a temporary password is stored in the owner-only `/config/.dashboard_initial_password` file at each start; it is not logged | `admin` / generated |
| `RSYNC_USER` | rsync user name | - |
| `RSYNC_PASSWORD` | **Required.** Shared secret for rsync, also authenticates the sender's calls to the receiver API | - |
| `ENGINE_API_KEY` | Separate shared secret for the receiver API (`/api/manifest`, `/api/stat`, `/api/delete`). Must match on both sides | `RSYNC_PASSWORD` |
| `ENGINE_API_PORT` | Receiver port for its control API, independent of the rsync port | `443` for HTTPS; `8080` in explicit tunnel mode |
| `ENGINE_API_HTTP_OVER_TUNNEL` | Allow HTTP only when the receiver API is reached over a private, independently authenticated and encrypted tunnel (such as a verified tailnet route). Never use for an untrusted LAN or exposed port. | `false` |
| `TAILSCALE_AUTHKEY` | Tailscale auth key for the built-in mesh VPN | - |
| `TAILSCALE_UP_ARGS` | Extra arguments for `tailscale up` | - |
| `DB_PATH` | SQLite database file | `/config/history.db` |

### Sender

| Variable | Description | Default / example |
| :--- | :--- | :--- |
| `DEST_HOST` | Receiver hostname or IP | `192.168.1.50` |
| `DEST_MODULE` | rsync module on the receiver | `video-sync` |
| `SYNC_N_SOURCE` | Source path for engine `N` (1-10) | `/source/movies` |
| `SYNC_N_TARGET` | Target path for engine `N` (1-10) | `media/movies` |
| `SYNC_N_RULE` | Sync rule (`standard`, `series`, `flat`) | `series` |
| `SYNC_INCLUDE` | Global file filter | `*.mkv,*.mp4,*.avi` |
| `SYNC_N_INCLUDE` | Per-engine file filter override | `*.txt` |
| `BWLIMIT_MBPS` | Initial global bandwidth limit in Mbps, shared by all engines. The value saved in the dashboard wins | `0` (unlimited) |
| `POLL_INTERVAL` | Seconds between change checks | `60` |
| `WATCH_INTERVAL` | Seconds between full reconciliation scans | `43200` (12 h) |
| `MIN_DISK_SPACE_GB` | Refuse to start if free disk space is below this | `0` (off) |
| `DISCORD_WEBHOOK_URL` | Discord webhook for alerts | `https://...` |
| `TELEGRAM_BOT_TOKEN` / `TELEGRAM_CHAT_ID` | Telegram alerts | `123456:ABC...` / `987654321` |

### Receiver

| Variable | Description | Default |
| :--- | :--- | :--- |
| `SOURCE_DIR` | Root directory for manifests and synced targets | `/data` |
| `RSYNC_MODULE_PATH` | Filesystem path of the rsync module root | `/data` |
| `RSYNC_HOSTS_ALLOW` | rsync `hosts allow`, e.g. the sender IP or `100.64.0.0/10` | `*` |
| `RSYNC_UID` / `RSYNC_GID` | User/group the rsync daemon writes files as | `root` |

Scans use 8 parallel workers to keep CPU use low.

### Notifications

- **Discord:** Server Settings → Integrations → Webhooks → New Webhook → pick a
  channel → **Copy Webhook URL** into `DISCORD_WEBHOOK_URL`.
- **Telegram:** get a bot token from [@BotFather](https://t.me/botfather) with
  `/newbot`. Get your chat ID from [@getIDbot](https://t.me/getidbot), or add the bot
  to a group and ask [@myidbot](https://t.me/myidbot) there.

## 🔒 Security

- **No port forwarding needed.** With the built-in Tailscale, traffic stays inside
  your private WireGuard® mesh and is end-to-end encrypted.
- **Receiver auth.** The receiver refuses to start without `RSYNC_PASSWORD` (or with
  the old `secretpassword` default). The same secret, or `ENGINE_API_KEY`,
  authenticates the sender's manifest, stat and delete calls.
- **Protect the receiver control connection.** Sender control requests (manifest,
  file metadata, deletes, storage readiness and health) now default to HTTPS with
  certificate verification. Expose the receiver's HTTP service only behind a TLS
  reverse proxy with a certificate trusted by the sender and valid for the
  configured receiver hostname. Set `ENGINE_API_PORT` if it is not 443.
  Existing deployments already using an authenticated encrypted private tunnel
  can set `ENGINE_API_HTTP_OVER_TUNNEL=true` on the sender to retain direct HTTP
  on port 8080. Verify the configured host resolves through that tunnel first.
  This option does not create or verify a tunnel, and TLS failure never falls
  back to HTTP. Keep the receiver's direct HTTP port inaccessible from untrusted
  networks. These settings do not encrypt the separate rsync transport.
- **Dashboard login** is on by default, including in the published image. Older
  images baked in `AUTH_ENABLED=false`; if you relied on that, set it explicitly,
  ideally only on a loopback or VPN-bound port. Five failed logins block that IP for
  up to 15 minutes; behind a reverse proxy all clients share the proxy's IP.
  Sessions last 24 hours, live in memory (a restart logs everyone out) and are
  revoked on logout. State-changing routes, logout included, are `POST`-only and
  reject cross-origin requests.
  The session cookie is `Secure` only over HTTPS (directly or via a proxy sending
  `X-Forwarded-Proto: https`), so put the dashboard behind a TLS reverse proxy if it
  is reachable beyond your LAN. When using the generated password, an authorized
  operator can retrieve it with `docker exec <container> cat /config/.dashboard_initial_password`.
  If an older startup log was shared, restart with a newly provisioned `ADMIN_PASS`.
- **Engine API.** Five wrong keys on an endpoint block that IP for up to 15 minutes, including a
  sender with a mistyped key. The rsync daemon has no such limit, so use a long
  random `RSYNC_PASSWORD`.
- **Browser hardening.** Every response carries a Content-Security-Policy
  (same-origin scripts, styles and connections; no framing), `X-Frame-Options: DENY`,
  `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin` and, over HTTPS,
  `Strict-Transport-Security`. Dashboard pages and API answers are sent `no-store`.
  The policy still allows inline scripts and styles, which the templates use.
- **No third parties.** The dashboard loads nothing from other hosts. The only
  outbound calls are to your receiver and to Discord/Telegram if you configure them.
- **Data kept.** Sync history (file paths, sizes, dashboard actions with the admin
  user name) is pruned after 30 days. Secrets stay in `/config`: `config.json` and
  the rsync secrets are owner-only (`0600`). The shared-token files sit in your
  source and destination folders, outside `/config`. Nothing is encrypted at rest, so
  protect the config volume, the token files and their backups.
- **rsync on port 873 is unencrypted.** Run it over Tailscale or a VPN and restrict
  it with `RSYNC_HOSTS_ALLOW`.
- **Notifications** accept only `https://discord.com/api/webhooks/...` URLs and don't
  follow redirects.
- **Capabilities.** `NET_ADMIN` and `/dev/net/tun` are only needed for Tailscale;
  drop them if you don't use it. The bundled compose files set `no-new-privileges`.
- **Report a vulnerability** privately through
  [GitHub security advisories](https://github.com/arumes31/schnorarr/security/advisories/new).
- **Small footprint.** One static binary; rsync is the only external dependency.

**Best practices:** mount sender sources `:ro` (Schnorarr never writes to them), keep
`/config` on a persistent volume, and give the container at least 512 MB RAM for
libraries over 100k files.

## 🔌 API reference

### Sender

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/health` | `GET` | Liveness (no login needed) |
| `/login` / `/logout` | `POST` | Start / end a dashboard session |
| `/history` | `GET` | Sync events, 50 per page (`?page=`, `?q=`) |
| `/history/export` | `GET` | Full sync history as a download |
| `/api/settings/bwlimit` | `POST` | Change the global bandwidth limit |
| `/api/storage-ready` | `GET` | Check storage readiness and the shared token |
| `/ws` | `GET` | WebSocket for live transfers, events and logs |
| `/api/engines/bulk` | `POST` | `{"ids": [...], "action": "sync"\|"pause"\|"resume"}` |
| `/api/engine/:id/sync` | `POST` | Start a manual sync |
| `/api/engine/:id/pause` | `POST` | Pause an engine |
| `/api/engine/:id/resume` | `POST` | Resume an engine |
| `/api/engine/:id/approve` | `POST` | Approve pending deletions (`approve-list` takes `{"files": [...]}`) |
| `/api/engine/:id/preview` | `GET` | Files that *would* sync (dry run) |
| `/api/engine/:id/alias` | `POST` | Set a display name (max 64 bytes) |
| `/api/engine/:id/shared-token` | `GET` | Shared token file instructions |

### Receiver (authenticated with `ENGINE_API_KEY` / `RSYNC_PASSWORD`)

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/api/manifest` | `GET` | Directory manifest for diffing |
| `/api/stat` | `GET` | Size and existence of a remote file |
| `/api/delete` | `POST` / `DELETE` | Remove deleted or pruned files |

All dashboard routes need a session cookie unless `AUTH_ENABLED=false`. The receiver
key goes in the `X-Schnorarr-Engine-Key` header.

## 🩺 Troubleshooting

- **Receiver offline:** check that `DEST_HOST` is reachable from the sender container
  and ports `873` (rsync) and `8080` (API) are open.
- **Engine stuck on STORAGE WAIT:** the token file is missing or wrong in the source
  or destination folder, or the share is not mounted. The engine card shows which side failed.
- **Permission denied:** check `RSYNC_UID` / `RSYNC_GID` on the receiver and that the
  container can write to the mounted volume.

## 🧑‍💻 Development workflow

1. Branch from `main` (`fix/...`, `feat/...`, `docs/...`); `main` only takes pull requests.
2. Commit with a conventional prefix, e.g. `fix(security): ...`, `docs: ...`, `ci: ...`.
3. Run the checks below. `cp scripts/pre-push.sh .git/hooks/pre-push` runs the Go
   lint and tests on every push; the Node UI tests still need a manual run.
4. Open a pull request. CI runs golangci-lint, build, tests and govulncheck; CodeQL,
   gitleaks and dependency review run alongside. Merge when everything is green.
5. Pushes to `main` build the image on GHCR; a `v*.*.*` tag cuts a release. Dependabot
   opens weekly updates for Go modules, Actions and the base image.

## 📐 Coding standards

- `gofmt` formatting and a clean `golangci-lint run`.
- SQL always uses `?` placeholders; schema changes go in a new numbered file under
  `internal/monitor/database/migrations/`.
- HTML goes through `html/template`. In `dashboard.js`, pass anything dynamic through
  `escapeHtml` before it reaches `innerHTML`.
- Dashboard routes are wrapped in `h.auth`, and anything that changes state calls
  `requirePOST`. Receiver routes go through `engineAuth`.
- Paths from a request are checked with `filepath.IsLocal` or `Receiver.Resolve`, and
  deletes go through `os.Root`.
- Never log secrets: the rsync password, API keys, webhook URLs and bot tokens.
- Assets ship inside the binary (`internal/ui/web`); don't add CDN links.

## 🧪 Testing

Unit tests sit next to the code as `*_test.go` (table-driven, `httptest` for handlers,
`t.TempDir()` for the filesystem). The dashboard script has Node tests.

```sh
go test ./...
node --test scripts/ui.test.cjs
RSYNC_PASSWORD=some-long-test-secret docker compose -f docker-compose.test.yml up --build   # sender + receiver end to end
```

No Go toolchain locally? Run it in Docker:

```sh
docker run --rm -v "$PWD:/src" -w /src golang:1.27.5 go test ./...
```

## 🤝 Contributing

Issues and pull requests are welcome. Keep changes small, add a test for new logic,
and update this README when behaviour or configuration changes. Good files to copy
the style from:

- [`internal/monitor/handlers/auth.go`](../internal/monitor/handlers/auth.go): a route
  with auth, CSRF and rate limiting.
- [`internal/app/handler_delete.go`](../internal/app/handler_delete.go): safe handling
  of a path that comes from the network.
- [`internal/storage/receiver_test.go`](../internal/storage/receiver_test.go): test layout.

## 📜 License

MIT. See [LICENSE](../LICENSE).
