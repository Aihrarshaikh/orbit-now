# Orbit Now

> **Currently in progress** — Launchpad, Dockyard, Gateway, Pulse, and Telemetry work. Mission Control will use a **custom domain** on this Windows PC; launched apps stay on Cloudflare Quick Tunnels. See [ROADMAP.md](./ROADMAP.md).

Self-hosted deployment platform. A dedicated Windows laptop becomes your own mini Railway / Render / Coolify — zero cloud hosting cost beyond electricity and home internet.

You fly everything from **Mission Control** in the browser (including from a Mac). After setup, you should not need to RDP or SSH into the Windows machine for day-to-day launches.

---

## Hosting plan

| | Mission Control | Launched apps |
| --- | --- | --- |
| **Public access** | Your domain → this Windows PC | Cloudflare Quick Tunnel per app |
| **Stable name** | Domain hostname | App **alias** (URL may change) |

---

## System map

```text
Orbit Now
│
├── Mission Control (UI)         → Next.js admin panel (custom domain planned)
├── Mission Core (Go API)        → orchestrates everything
├── Launchpad (Deployment Engine)→ ZIP → detect → build → run
├── Dockyard (Docker)            → isolated containers per app
├── Gateway (Tunnel Manager)     → Cloudflare Quick Tunnel for launched apps
├── Pulse (Health Monitoring)    → health checks
├── Telemetry (Metrics)          → CPU / memory / uptime
└── Black Box (Logs)             → container log viewer
```

---

## How a launch works

```text
You (browser)
    │
    ▼
Mission Control
    │
    ▼
Mission Core
    │
    ├── Launchpad  → extract ZIP, detect stack, build image
    ├── Dockyard   → run container, allocate port
    ├── Gateway    → Cloudflare Quick Tunnel → public URL
    ├── Pulse      → health checks
    ├── Telemetry  → resource metrics (planned)
    └── Black Box  → stream logs
         │
         ▼
      SQLite metadata (alias, status, port, tunnel URL)
```

**Flow today:**

1. Open **Mission Control** in your browser (`http://localhost:3000` or LAN).
2. Open **Launchpad**, upload a project ZIP, set name + alias.
3. **Launchpad** + **Dockyard** build and start the container.
4. **Gateway** opens a Cloudflare Quick Tunnel and stores the public URL against the alias.
5. Status updates live (`queued` → `building` → `running` / `healthy`).
6. Use **Open public**, **Restart**, **Stop**, **Start**, **Black Box** (logs), or **Delete**.

**Note:** Quick Tunnel URLs change when a tunnel restarts. The **alias** stays permanent; Mission Control updates the mapped URL automatically.

---

## Features

### Working now

| System | Capability |
| --- | --- |
| Mission Control | Dashboard, deploy UI, app cards, server status |
| Mission Core | Go API + SQLite metadata |
| Launchpad | ZIP upload, framework detection, Dockerfile generation |
| Dockyard | Docker build/run, restart/stop/start/delete |
| Gateway | Cloudflare Quick Tunnel **per launched app** |
| Pulse | Health checks + auto-restart |
| Telemetry | Live CPU / memory / uptime on Fleet cards |
| Black Box | View container logs |

Supported stacks: static HTML, Vite, Next.js, Express/Node, Go, Python, or a custom `Dockerfile`.

Sample payload: `samples/test-site.zip`

### Coming next

| System | Capability |
| --- | --- |
| Ops | Windows boot autostart |
| Mission Control domain | Custom domain → this PC (no Quick Tunnel dependency) |

---

## Project layout

```text
apps/web/     Mission Control (Next.js)
apps/api/     Mission Core + Launchpad + Dockyard + Gateway + Pulse (Go)
samples/      Example projects to upload
data/         Runtime DB / uploads (not committed)
ROADMAP.md    Plan and build order
```

---

## Run on Windows

**Prerequisites:** Docker Desktop (running), Go, Node.js.

Terminal 1 — Mission Core:

```powershell
cd apps\api
go run ./cmd/server
```

Terminal 2 — Mission Control:

```powershell
cd apps\web
npm install
npm run dev
```

Open **http://localhost:3000**

---

## Launch a project

1. Zip your project folder (or use `samples/test-site.zip`).
2. In Mission Control, open **Launchpad**.
3. Enter a name and alias (alias: lowercase letters, numbers, hyphens).
4. Upload the ZIP and wait for status **running**.
5. Click **Open public** to visit the Cloudflare URL (or **Open local** while Gateway is still connecting).

### What should be in the ZIP?

Your normal project root — for example:

- Static: `index.html` (+ CSS/JS)
- Node: `package.json` and source files
- Go: `go.mod` and source
- Python: `requirements.txt` and an entry file
- Or ship your own `Dockerfile`

---

## Config

| Variable | Default | Purpose |
| --- | --- | --- |
| `API_HOST` | `127.0.0.1` | Mission Core bind host |
| `API_PORT` | `8080` | Mission Core port |
| `DATABASE_PATH` | `../../data/platform.db` | SQLite path |
| `API_ORIGIN` | `http://127.0.0.1:8080` | Mission Control → Core proxy |
| `CONTROL_PORT` | `3000` | Mission Control port (for optional Admin Gateway) |
| `ADMIN_GATEWAY` | `0` | Set `1` to expose Mission Control via Quick Tunnel (temporary) |
| `PULSE_INTERVAL_SEC` | `45` | Seconds between health checks |

---

## Design goals

- Zero recurring cloud cost
- Windows laptop as the only server
- Browser-based Mission Control (stable domain planned)
- Docker-first isolation via Dockyard
- Stable aliases independent of app Gateway URLs
- Fully automated launches
