"use client";

import { useCallback, useEffect, useRef, useState } from "react";

type Health = {
  status: "healthy" | "unhealthy";
  uptimeSec: number;
  adminUrl?: string;
  controlPort?: number;
};
type App = {
  id: string;
  name: string;
  alias: string;
  status: string;
  framework: string;
  internalPort: number;
  tunnelUrl: string;
  lastError: string;
};

const navItems = [
  ["Overview", "grid"],
  ["Launchpad", "upload"],
  ["Fleet", "box"],
  ["Pulse", "pulse"],
] as const;

function Icon({ name }: { name: string }) {
  const paths: Record<string, React.ReactNode> = {
    grid: <><rect x="3" y="3" width="7" height="7" rx="1" /><rect x="14" y="3" width="7" height="7" rx="1" /><rect x="3" y="14" width="7" height="7" rx="1" /><rect x="14" y="14" width="7" height="7" rx="1" /></>,
    upload: <><path d="M12 16V4m0 0L7 9m5-5 5 5" /><path d="M4 15v5h16v-5" /></>,
    box: <><path d="m4 7 8-4 8 4-8 4-8-4Z" /><path d="m4 7 8 4 8-4v10l-8 4-8-4V7Z" /><path d="M12 11v10" /></>,
    pulse: <path d="M3 12h4l2.2-6 4.2 12 2.1-6H21" />,
    plus: <path d="M12 5v14M5 12h14" />,
    close: <path d="M6 6l12 12M18 6 6 18" />,
  };

  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      {paths[name]}
    </svg>
  );
}

function formatUptime(seconds = 0) {
  if (seconds < 60) return `${seconds}s`;
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`;
  return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`;
}

function toAlias(name: string) {
  return name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 32);
}

function isOnline(status: string) {
  return status === "running" || status === "healthy";
}

function pillClass(status: string) {
  if (status === "running" || status === "healthy") return "pill";
  if (status === "queued" || status === "building") return "pill busy";
  if (status === "failed" || status === "unhealthy") return "pill bad";
  return "pill idle";
}

function greeting() {
  const hour = new Date().getHours();
  if (hour < 12) return "Good morning, commander.";
  if (hour < 18) return "Good afternoon, commander.";
  return "Good evening, commander.";
}

export default function Home() {
  const [health, setHealth] = useState<Health | null>(null);
  const [apps, setApps] = useState<App[]>([]);
  const [apiError, setApiError] = useState(false);
  const [deployOpen, setDeployOpen] = useState(false);
  const [logsApp, setLogsApp] = useState<App | null>(null);
  const [logs, setLogs] = useState("");
  const [busyId, setBusyId] = useState("");

  const [copied, setCopied] = useState(false);

  const load = useCallback(async () => {
    try {
      const [healthResponse, appsResponse] = await Promise.all([
        fetch("/api/health", { cache: "no-store" }),
        fetch("/api/apps", { cache: "no-store" }),
      ]);
      if (!healthResponse.ok || !appsResponse.ok) throw new Error("API unavailable");
      setHealth((await healthResponse.json()) as Health);
      const appsData = (await appsResponse.json()) as { apps: App[] };
      setApps(appsData.apps);
      setApiError(false);
    } catch {
      setApiError(true);
    }
  }, []);

  useEffect(() => {
    const immediate = window.setTimeout(load, 0);
    const timer = window.setInterval(load, 5_000);
    return () => {
      window.clearTimeout(immediate);
      window.clearInterval(timer);
    };
  }, [load]);

  const action = async (app: App, verb: "restart" | "stop" | "start" | "delete") => {
    if (verb === "delete" && !window.confirm(`Scrub "${app.name}" from Dockyard? This removes its container, image, and files.`)) {
      return;
    }
    setBusyId(app.id);
    try {
      const response = await fetch(
        verb === "delete" ? `/api/apps/${app.id}` : `/api/apps/${app.id}/${verb}`,
        { method: verb === "delete" ? "DELETE" : "POST" },
      );
      if (!response.ok) {
        const body = (await response.json().catch(() => null)) as { error?: string } | null;
        window.alert(body?.error ?? `Failed to ${verb} ${app.name}`);
      }
    } finally {
      setBusyId("");
      void load();
    }
  };

  const openLogs = async (app: App) => {
    setLogsApp(app);
    setLogs("Opening Black Box…");
    try {
      const response = await fetch(`/api/apps/${app.id}/logs`, { cache: "no-store" });
      const body = (await response.json()) as { logs?: string; error?: string };
      setLogs(body.logs || body.error || "No telemetry in the Black Box yet.");
    } catch {
      setLogs("Black Box unreachable.");
    }
  };

  const copyAdminUrl = async () => {
    if (!health?.adminUrl) return;
    try {
      await navigator.clipboard.writeText(health.adminUrl);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      window.prompt("Copy Mission Control URL:", health.adminUrl);
    }
  };

  const running = apps.filter((app) => app.status === "running" || app.status === "healthy").length;
  const unhealthy = apps.filter((app) => app.status === "unhealthy").length;
  const building = apps.filter((app) => app.status === "queued" || app.status === "building").length;

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-mark" aria-hidden="true" />
          <div>
            <strong>Orbit Now</strong>
            <small>Mission Control</small>
          </div>
        </div>
        <nav aria-label="Mission Control navigation">
          {navItems.map(([label, icon], index) => (
            <button
              className={index === 0 ? "nav-item active" : "nav-item"}
              key={label}
              onClick={() => { if (icon === "upload") setDeployOpen(true); }}
            >
              <Icon name={icon} /><span>{label}</span>
            </button>
          ))}
        </nav>
        <div className="systems-panel">
          <p>Systems</p>
          <ul>
            <li><span className="sys-dot live" />Mission Core</li>
            <li><span className="sys-dot live" />Launchpad</li>
            <li><span className="sys-dot live" />Dockyard</li>
            <li><span className="sys-dot live" />Black Box</li>
            <li><span className="sys-dot live" />Gateway</li>
            <li><span className="sys-dot live" />Pulse</li>
            <li><span className="sys-dot pending" />Telemetry</li>
          </ul>
        </div>
        <div className="sidebar-status">
          <span className={apiError ? "status-dot error" : "status-dot"} />
          <div>
            <strong>{apiError ? "Core offline" : "Core online"}</strong>
            <small>Windows host</small>
          </div>
        </div>
      </aside>

      <main className="main">
        <header>
          <div>
            <p className="eyebrow">MISSION CONTROL</p>
            <h1>{greeting()}</h1>
            <p className="subtitle">Fleet status across Launchpad, Dockyard, and Mission Core.</p>
          </div>
          <button className="deploy-button" onClick={() => setDeployOpen(true)}>
            <Icon name="plus" />Open Launchpad
          </button>
        </header>

        {apiError && (
          <div className="notice">
            Mission Core is offline. Start it with <code>go run ./cmd/server</code> from <code>apps/api</code>.
          </div>
        )}

        {!apiError && health?.adminUrl && (
          <section className="admin-gateway" aria-label="Admin Gateway">
            <div>
              <p className="eyebrow">ADMIN GATEWAY (OPTIONAL)</p>
              <h2>Temporary Mission Control tunnel</h2>
              <p className="subtitle">
                Long-term plan: custom domain on this PC. This Quick Tunnel is only for temporary remote access.
              </p>
              <code className="admin-url">{health.adminUrl}</code>
            </div>
            <div className="admin-gateway-actions">
              <button type="button" className="ghost-button" onClick={() => void copyAdminUrl()}>
                {copied ? "Copied" : "Copy URL"}
              </button>
              <a className="deploy-button" href={health.adminUrl} target="_blank" rel="noreferrer">
                Open public
              </a>
            </div>
          </section>
        )}

        <section className="stats" aria-label="Mission statistics">
          <article>
            <span>Fleet online</span>
            <strong>{running}</strong>
            <small>{apps.length} total in Dockyard</small>
          </article>
          <article>
            <span>Pulse</span>
            <strong className="healthy"><i />{health?.status ?? (apiError ? "offline" : "checking")}</strong>
            <small>
              Core uptime {formatUptime(health?.uptimeSec)}
              {unhealthy > 0 ? ` · ${unhealthy} unhealthy` : " · fleet checks on"}
            </small>
          </article>
          <article>
            <span>Dockyard</span>
            <strong>{apps.filter((app) => app.status !== "failed").length}</strong>
            <small>Containers under management</small>
          </article>
          <article>
            <span>Launchpad</span>
            <strong>{building}</strong>
            <small>{building > 0 ? "Launch in progress" : "Pad is clear"}</small>
          </article>
        </section>

        <section className="applications">
          <div className="section-heading">
            <div>
              <h2>Fleet</h2>
              <p>Deployed applications managed by Orbit Now.</p>
            </div>
          </div>

          {apps.length === 0 ? (
            <div className="empty-state">
              <div className="empty-icon"><Icon name="box" /></div>
              <h3>No craft in Dockyard</h3>
              <p>Open Launchpad, upload a project ZIP, and Orbit Now will build and run it.</p>
              <button className="secondary-button" onClick={() => setDeployOpen(true)}>
                <Icon name="upload" />Open Launchpad
              </button>
            </div>
          ) : (
            <div className="app-grid">
              {apps.map((app) => (
                <article className="app-card" key={app.id}>
                  <div className="app-card-top">
                    <span className="app-mark">{app.name.slice(0, 1).toUpperCase()}</span>
                    <span className={pillClass(app.status)}>{app.status}</span>
                  </div>
                  <h3>{app.name}</h3>
                  <p>
                    {app.alias}
                    {app.framework && ` · ${app.framework}`}
                    {app.internalPort > 0 && ` · port ${app.internalPort}`}
                  </p>
                  {app.tunnelUrl ? (
                    <p className="gateway-url" title={app.tunnelUrl}>
                      Gateway · {app.tunnelUrl.replace(/^https?:\/\//, "")}
                    </p>
                  ) : isOnline(app.status) ? (
                    <p className="gateway-pending">Gateway connecting…</p>
                  ) : null}
                  {app.status === "failed" && app.lastError && (
                    <p className="card-error" title={app.lastError}>{app.lastError}</p>
                  )}
                  <div className="card-actions">
                    {isOnline(app.status) && (app.tunnelUrl || app.internalPort > 0) && (
                      <a
                        className="card-button"
                        href={app.tunnelUrl || `http://localhost:${app.internalPort}`}
                        target="_blank"
                        rel="noreferrer"
                      >
                        {app.tunnelUrl ? "Open public" : "Open local"}
                      </a>
                    )}
                    {app.status === "stopped" && (
                      <button className="card-button" disabled={busyId === app.id} onClick={() => action(app, "start")}>Start</button>
                    )}
                    {isOnline(app.status) && (
                      <>
                        <button className="card-button" disabled={busyId === app.id} onClick={() => action(app, "restart")}>Restart</button>
                        <button className="card-button" disabled={busyId === app.id} onClick={() => action(app, "stop")}>Stop</button>
                      </>
                    )}
                    {app.status === "unhealthy" && (
                      <button className="card-button" disabled={busyId === app.id} onClick={() => action(app, "restart")}>Restart</button>
                    )}
                    <button className="card-button" onClick={() => openLogs(app)}>Black Box</button>
                    <button className="card-button danger" disabled={busyId === app.id} onClick={() => action(app, "delete")}>Delete</button>
                  </div>
                </article>
              ))}
            </div>
          )}
        </section>
      </main>

      {deployOpen && (
        <DeployModal
          onClose={() => setDeployOpen(false)}
          onDeployed={() => { setDeployOpen(false); void load(); }}
        />
      )}

      {logsApp && (
        <div className="modal-overlay" onClick={() => setLogsApp(null)}>
          <div className="modal wide" onClick={(event) => event.stopPropagation()}>
            <div className="modal-head">
              <div>
                <p className="modal-kicker">BLACK BOX</p>
                <h3>{logsApp.name}</h3>
              </div>
              <button className="icon-button" onClick={() => setLogsApp(null)} aria-label="Close"><Icon name="close" /></button>
            </div>
            <pre className="logs-pre">{logs}</pre>
            <div className="modal-foot">
              <button className="secondary-button" onClick={() => void openLogs(logsApp)}>Refresh</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function DeployModal({ onClose, onDeployed }: { onClose: () => void; onDeployed: () => void }) {
  const [name, setName] = useState("");
  const [alias, setAlias] = useState("");
  const [aliasTouched, setAliasTouched] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const fileInput = useRef<HTMLInputElement>(null);

  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!file) {
      setError("Choose a ZIP file to launch.");
      return;
    }
    setSubmitting(true);
    setError("");

    const form = new FormData();
    form.set("name", name);
    form.set("alias", alias);
    form.set("file", file);

    try {
      const response = await fetch("/api/apps", { method: "POST", body: form });
      if (!response.ok) {
        const body = (await response.json().catch(() => null)) as { error?: string } | null;
        setError(body?.error ?? "Launch request failed.");
        return;
      }
      onDeployed();
    } catch {
      setError("Could not reach Mission Core.");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(event) => event.stopPropagation()}>
        <div className="modal-head">
          <div>
            <p className="modal-kicker">LAUNCHPAD</p>
            <h3>Launch a project</h3>
          </div>
          <button className="icon-button" onClick={onClose} aria-label="Close"><Icon name="close" /></button>
        </div>

        <form onSubmit={submit} className="deploy-form">
          <label>
            Mission name
            <input
              value={name}
              onChange={(event) => {
                setName(event.target.value);
                if (!aliasTouched) setAlias(toAlias(event.target.value));
              }}
              placeholder="My Portfolio"
              required
            />
          </label>

          <label>
            Alias
            <input
              value={alias}
              onChange={(event) => { setAliasTouched(true); setAlias(toAlias(event.target.value)); }}
              placeholder="my-portfolio"
              pattern="[a-z0-9][a-z0-9-]{1,30}[a-z0-9]"
              title="3-32 characters: lowercase letters, digits, hyphens"
              required
            />
            <small>Permanent callsign. Gateway URLs can change; the alias never does.</small>
          </label>

          <label>
            Payload ZIP
            <input
              ref={fileInput}
              type="file"
              accept=".zip"
              onChange={(event) => setFile(event.target.files?.[0] ?? null)}
              required
            />
            <small>Launchpad supports static, Vite, Next.js, Express, Node, Go, Python, or your own Dockerfile.</small>
          </label>

          {error && <p className="form-error">{error}</p>}

          <div className="modal-foot">
            <button type="button" className="ghost-button" onClick={onClose}>Abort</button>
            <button type="submit" className="deploy-button" disabled={submitting}>
              {submitting ? "Uploading…" : "Launch"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
