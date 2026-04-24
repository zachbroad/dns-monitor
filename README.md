# dns-monitor

Lightweight DNS uptime/drift monitor. Periodically resolves a set of configured DNS records, compares against expected answers, stores the history in SQLite, and serves an HTMX dashboard. Built with Go.

## Screenshots

**Dashboard** — current status per target plus a tail of recent checks.

<img src="docs/src/assets/screenshots/dashboard.png" alt="Dashboard" height="500">

**Target detail** — latest answer, uptime / latency stats, and the per-target history.

<img src="docs/src/assets/screenshots/target-detail.png" alt="Target detail" height="500">

## Features

- **YAML-driven targets** -- declare DNS records to watch (A, AAAA, CNAME, MX, TXT, ...) with per-target expected answers
- **Drift detection** -- each check is compared against the expected value set; mismatches are flagged in the history
- **SQLite history** -- every probe result is persisted via `modernc.org/sqlite` (pure Go -- no CGO, no external DB)
- **HTMX dashboard** -- server-rendered status page at `:8080`, no JS build step
- **Single binary, single file** -- one Go binary plus one SQLite file; trivial to run locally or in a container
- **Multi-arch container image** -- `linux/amd64` and `linux/arm64` published to GHCR on every push to `main`

## Architecture

dns-monitor runs as a single process with two cooperating loops backed by SQLite:

1. **Scheduler** -- on each tick of the configured `interval`, resolves every target concurrently using the Go resolver, compares the answer set against the target's `expect` list, and writes a row to the `checks` table.
2. **HTTP server** -- serves an HTMX-rendered dashboard that reads the latest check per target plus recent history, so the UI stays a thin view over the database.

There is no queue, no worker pool, no external state -- the database is the source of truth and the process is stateless beyond it.

## Tech Stack

- **Language:** Go 1.25
- **Database:** SQLite (`modernc.org/sqlite`, pure Go)
- **Config:** YAML (`gopkg.in/yaml.v3`)
- **UI:** `html/template` + HTMX
- **Docs:** Astro Starlight (in `docs/`)
- **Containerization:** Docker (distroless runtime), GitHub Actions -> GHCR

## Getting Started

### Docker (recommended)

```bash
docker run --rm -p 8080:8080 -v dns-monitor-data:/data \
  ghcr.io/zachbroad/dns-monitor:latest
```

The image bundles the default `config.yaml`. Mount your own at `/app/config.yaml` to override, and set `db_path: /data/dns-monitor.db` to persist history to the volume.

### Local development

Prerequisites: Go 1.25+.

```bash
go run ./cmd/dns-monitor
```

The server listens on `:8080` by default. Open http://localhost:8080.

### Configuration

All settings live in `config.yaml` next to the binary:

| Key | Default | Description |
|---|---|---|
| `interval` | `30s` | How often every target is re-resolved |
| `listen` | `:8080` | HTTP listen address |
| `db_path` | `dns-monitor.db` | SQLite database file |
| `targets[].name` | -- | Human-readable target identifier |
| `targets[].host` | -- | Hostname to resolve |
| `targets[].type` | -- | Record type (`A`, `AAAA`, `CNAME`, `MX`, `TXT`, ...) |
| `targets[].expect` | -- | List of expected answers; a probe is flagged if the resolved set diverges |

Example:

```yaml
interval: 30s
listen: ":8080"
db_path: "dns-monitor.db"
targets:
  - name: example-a
    host: example.com
    type: A
    expect:
      - 93.184.216.34
```

### Running tests

```bash
go test ./...
```

## Docs

Full documentation site (Astro Starlight) is under `docs/` and published to GitHub Pages at https://zachbroad.github.io/dns-monitor.

```bash
cd docs && npm run dev
```

## CI/CD

- **`.github/workflows/docker.yml`** -- builds multi-arch images on every push to `main` and on tags, publishes to `ghcr.io/zachbroad/dns-monitor`.
- **`.github/workflows/docs.yml`** -- builds the Starlight site and deploys to GitHub Pages when `docs/` changes.
itHub Pages when `docs/` changes.
