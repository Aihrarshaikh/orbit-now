# Orbit

Self-hosted deployment platform. Runs on a Windows laptop and is managed from a browser — a lightweight alternative to Railway, Render, or Coolify.

## Features

- Next.js admin dashboard
- Go API with SQLite metadata storage
- Deploy apps from a ZIP upload
- Automatic project type detection (static, Vite, Next.js, Express/Node, Go, Python, or custom Dockerfile)
- Automatic Docker image build and container startup
- Alias system for stable app names
- View logs, restart, stop, start, and delete apps
- Server health status in the dashboard
- Sample static site included for testing (`samples/test-site.zip`)

## Run on Windows

Terminal 1:

```powershell
cd apps\api
go run ./cmd/server
```

Terminal 2:

```powershell
cd apps\web
npm install
npm run dev
```

Open http://localhost:3000

## Deploy

Use **Deploy project** in the dashboard and upload a project ZIP (or `samples/test-site.zip`).

## Config

| Variable | Default | Purpose |
| --- | --- | --- |
| `API_HOST` | `127.0.0.1` | API bind host |
| `API_PORT` | `8080` | API port |
| `DATABASE_PATH` | `../../data/platform.db` | SQLite path |
| `API_ORIGIN` | `http://127.0.0.1:8080` | Web → API proxy target |
