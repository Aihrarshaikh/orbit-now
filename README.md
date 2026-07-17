# Orbit

> **Currently in progress** — local deploy on Windows works. Public Cloudflare tunnels, Mac remote management, health monitoring, and boot autostart are still being built.

Self-hosted deployment platform. It turns a dedicated Windows laptop into your own mini Railway / Render / Coolify — zero cloud hosting cost beyond electricity and home internet.

You manage everything from a browser (including from a Mac). After setup, you should not need to RDP or SSH into the Windows machine for day-to-day deploys.

---

## How it works

```text
You (browser on Mac or Windows)
        │
        ▼
  Orbit Admin Panel  (Next.js)
        │
        ▼
  Orbit API  (Go)
        │
        ├── SQLite  (app metadata, aliases, status)
        ├── Docker  (build + run each app in its own container)
        └── cloudflared  (planned: public URL per app)
```

**Flow today:**

1. Open the admin dashboard in your browser.
2. Click **Deploy project** and upload a project ZIP.
3. The Go API extracts the ZIP, detects the project type, generates a Dockerfile if needed, builds a Docker image, and starts a container.
4. The app gets a stable **alias** (e.g. `portfolio`) and a local port (e.g. `10000`).
5. Status updates live on the dashboard (`queued` → `building` → `running`).
6. You can **Open**, **Restart**, **Stop**, **Start**, view **Logs**, or **Delete** the app.

**Planned next:** each running app gets a Cloudflare Quick Tunnel (`*.trycloudflare.com`). The API stores that URL against the alias so the public link can change while the alias stays the same — and you can manage the whole server from your Mac over the internet.

---

## Features

### Working now

- Next.js admin dashboard (server health, app list, deploy UI)
- Go API with SQLite metadata storage
- Deploy from ZIP upload
- Automatic project detection:
  - Static HTML
  - Vite
  - Next.js
  - Express / Node
  - Go
  - Python
  - Custom `Dockerfile`
- Automatic Docker image build and container startup
- Alias system for permanent app names
- View logs, restart, stop, start, delete
- Sample test site included (`samples/test-site.zip`)

### Coming next

- Cloudflare Quick Tunnel per app (public URLs)
- Automatic tunnel URL sync when tunnels restart
- Health checks and auto-restart
- Windows boot autostart (Docker + API + admin panel)
- Manage fully from Mac without touching the Windows laptop

---

## Project layout

```text
apps/api/     Go API (Gin + SQLite + Docker CLI)
apps/web/     Next.js admin panel
samples/      Example projects to upload
data/         Runtime DB / uploads (not committed)
```

---

## Run on Windows

**Prerequisites:** Docker Desktop (running), Go, Node.js.

Terminal 1 — API:

```powershell
cd apps\api
go run ./cmd/server
```

Terminal 2 — Admin UI:

```powershell
cd apps\web
npm install
npm run dev
```

Open **http://localhost:3000**

---

## Deploy a project

1. Zip your project folder (or use `samples/test-site.zip`).
2. In the dashboard, click **Deploy project**.
3. Enter a name and alias (alias: lowercase letters, numbers, hyphens).
4. Upload the ZIP and wait for status **running**.
5. Click **Open** to view the app (currently on `http://localhost:<port>`).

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
| `API_HOST` | `127.0.0.1` | API bind host |
| `API_PORT` | `8080` | API port |
| `DATABASE_PATH` | `../../data/platform.db` | SQLite path |
| `API_ORIGIN` | `http://127.0.0.1:8080` | Web → API proxy target |

---

## Design goals

- Zero recurring cloud cost
- Windows laptop as the only server
- Browser-based management
- Docker-first isolation for every app
- Stable aliases independent of public URLs
- Fully automated builds and deploys
