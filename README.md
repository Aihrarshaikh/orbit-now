# Orbit Now

> **Currently in progress** — Launchpad (local ZIP deploys) and Dockyard work on Windows. Gateway, Pulse, Telemetry, and full Mac remote control are still being built.

Self-hosted deployment platform. A dedicated Windows laptop becomes your own mini Railway / Render / Coolify — zero cloud hosting cost beyond electricity and home internet.

You fly everything from **Mission Control** in the browser (including from a Mac). After setup, you should not need to RDP or SSH into the Windows machine for day-to-day launches.

---

## System map

```text
Orbit Now
│
├── Mission Control (UI)         → Next.js admin panel
├── Mission Core (Go API)        → orchestrates everything
├── Launchpad (Deployment Engine)→ ZIP → detect → build → run
├── Dockyard (Docker)            → isolated containers per app
├── Gateway (Tunnel Manager)     → public URLs (in progress)
├── Pulse (Health Monitoring)    → health checks (planned)
├── Telemetry (Metrics)          → CPU / memory / uptime (planned)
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
    ├── Gateway    → public tunnel URL (coming next)
    ├── Pulse      → health checks (planned)
    ├── Telemetry  → resource metrics (planned)
    └── Black Box  → stream logs
         │
         ▼
      SQLite metadata (alias, status, port, tunnel URL)
```

**Flow today:**

1. Open **Mission Control** in your browser.
2. Open **Launchpad**, upload a project ZIP, set name + alias.
3. **Launchpad** + **Dockyard** build and start the container.
4. The app gets a stable **alias** (e.g. `portfolio`) and a local port.
5. Status updates live (`queued` → `building` → `running`).
6. Use **Open**, **Restart**, **Stop**, **Start**, **Black Box** (logs), or **Delete**.

**Coming next:** **Gateway** attaches a Cloudflare Quick Tunnel (`*.trycloudflare.com`) per app. The alias stays permanent while the public URL can change.

---

## Features

### Working now

| System | Capability |
| --- | --- |
| Mission Control | Dashboard, deploy UI, app cards, server status |
| Mission Core | Go API + SQLite metadata |
| Launchpad | ZIP upload, framework detection, Dockerfile generation |
| Dockyard | Docker build/run, restart/stop/start/delete |
| Black Box | View container logs |

Supported stacks: static HTML, Vite, Next.js, Express/Node, Go, Python, or a custom `Dockerfile`.

Sample payload: `samples/test-site.zip`

### Coming next

| System | Capability |
| --- | --- |
| Gateway | Cloudflare Quick Tunnel per app + URL sync |
| Pulse | Health checks + auto-restart |
| Telemetry | CPU / memory / uptime on cards |
| Ops | Windows boot autostart, Mac-only day-to-day management |

---

## Project layout

```text
apps/web/     Mission Control (Next.js)
apps/api/     Mission Core + Launchpad + Dockyard + Black Box (Go)
samples/      Example projects to upload
data/         Runtime DB / uploads (not committed)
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
5. Click **Open** (currently `http://localhost:<port>` until Gateway ships).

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

---

## Design goals

- Zero recurring cloud cost
- Windows laptop as the only server
- Browser-based Mission Control
- Docker-first isolation via Dockyard
- Stable aliases independent of Gateway URLs
- Fully automated launches
