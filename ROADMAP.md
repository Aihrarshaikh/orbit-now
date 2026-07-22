# Orbit Now — Plan & roadmap

## Hosting plan (decided)

| Surface | How it is exposed | Notes |
| --- | --- | --- |
| **Mission Control** | **Custom domain → this Windows PC** | Not dependent on Cloudflare Quick Tunnels. Domain + reverse proxy / port forward / named tunnel TBD. |
| **Launched apps** | **Cloudflare Quick Tunnels** (`*.trycloudflare.com`) | Per-app public URLs via Gateway. Alias stays stable when the URL changes. |

### Why

- Control panel needs a **stable** bookmarkable URL (real domain).
- Apps can stay on free Quick Tunnels (URLs may rotate; aliases do not).
- Admin Quick Tunnel is **optional** (`ADMIN_GATEWAY=1`) for temporary testing only.

### Access model

```text
Mac browser
   │
   ├── Mission Control  →  https://your-domain.example  →  Windows :3000
   │
   └── App sites        →  https://*.trycloudflare.com  →  Windows :10xxx (Dockyard)
```

Day-to-day: manage from Mac via the domain. Physical Windows access only for power/network failures (and until boot autostart lands).

---

## Status

| System | Status |
| --- | --- |
| Mission Control | Working (local / LAN) |
| Mission Core | Working |
| Launchpad | Working |
| Dockyard | Working |
| Gateway (apps) | Working |
| Gateway (admin Quick Tunnel) | Optional / off by default |
| Black Box | Working |
| Pulse | Working |
| Telemetry | Working |
| Custom domain for Mission Control | Planned |
| Windows boot autostart | Planned |

---

## Build order

1. ~~App Gateway (Cloudflare per deploy)~~
2. ~~Document hosting plan; Admin Gateway opt-in~~
3. ~~Pulse — health checks + auto-restart~~
4. ~~Telemetry — CPU / memory / uptime on Fleet cards~~
5. **Boot autostart** — Docker + Core + Mission Control + app tunnels
6. **Custom domain** — point domain at Mission Control on this PC

---

## Out of scope for current v1

- GitHub deploy-on-push
- Multi-user auth
- Managed DB containers
- Custom domains per *app* (apps stay on Quick Tunnels for now)
