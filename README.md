<div align="center">

# ⛵ Sloop

**A lightweight, self-hosted cockpit for your whole VPS fleet — right from the browser.**

Manage every server you own from one panel: a real SSH terminal that *survives reattach*, a drag-and-drop file manager, live metrics, and process/service/firewall control. Built for people who run a handful of VPS and are tired of juggling SSH windows.

</div>

---

## Why Sloop?

A sloop is a small, single-masted sailboat — nimble enough for one person to handle, yet capable of crossing oceans. This project is the same idea applied to server administration: a **single, lightweight stack** that one admin can use to command a fleet of machines, without the weight of Cockpit, Webmin, or a full PaaS.

Most web panels give you a terminal that **breaks the moment you leave the tab** — come back and `htop` is a pile of garbage, your session is gone, and nothing syncs to your phone. Sloop is built around fixing exactly that.

### What makes it different

- 🔁 **Persistent, reattachable terminals.** Sessions live on the server. Close the tab, switch networks, or open it on another device — when you come back, Sloop rebuilds a **clean screen** (not raw replay), so `htop`, `vim`, `codex`/`grok` TUIs, etc. render perfectly. Shell scrollback is preserved.
- 📡 **Real-time multi-device sync.** Open a terminal tab on your laptop and it appears on your phone **instantly**, pushed over WebSocket. Close or rename it anywhere, it updates everywhere.
- 📱 **Mobile-first terminal.** A **built-in on-screen keyboard** (full QWERTY + symbol layers) plus a key bar with Ctrl, Esc, Tab, arrows, `^C`/`^D`/`^Z`/`^L`, and font-size controls. Tapping the terminal never pops the native OS keyboard, and swiping won't scroll or reload the page. iOS + Android.
- 🗂️ **Built for fleets.** Organize servers into **groups**, **duplicate** an entry to spin up a near-identical host, and store **reusable credentials** so a shared SSH key is entered once and picked from a list thereafter.
- 🔐 **Sane security defaults.** JWT in an HttpOnly cookie, bcrypt password hashing, login rate limiting, **AES-256-GCM** encrypted SSH credentials at rest, and SSH host-key fingerprint pinning.

---

## Features

| Area | What you get |
|------|--------------|
| **Dashboard** | All your VPS at a glance with live online/offline status. |
| **Servers** | Add/edit/delete, organize into **groups**, **duplicate** an entry (keeps the credential, just change the host), and reuse **saved credentials**. |
| **Terminal** | Full xterm.js terminal over SSH, multi-tab with **rename**, server-side VT emulation, clean reattach, real-time cross-device tab sync, built-in mobile keyboard. |
| **Files** | SFTP browser: navigate, upload (drag & drop, multi-file with progress), download, mkdir, rename, and **recursive** delete. Clear permission/not-found errors. |
| **Metrics** | Live CPU / memory / load average / uptime, a CPU+memory chart, and per-mount disk usage bars. |
| **Processes** | List and kill processes, start/stop/restart systemd services, view/add/delete UFW firewall rules (with safety warnings). |
| **Security** | JWT auth, bcrypt, brute-force rate limiting, encrypted credentials, host-key pinning, audit log. |
| **Ops** | One `docker compose` stack (Caddy + Next.js + Go), health checks, in-place DB migrations on upgrade. |

---

## Tech stack

- **Backend:** Go — [chi](https://github.com/go-chi/chi) router, [gorilla/websocket](https://github.com/gorilla/websocket), [pkg/sftp](https://github.com/pkg/sftp), `golang.org/x/crypto/ssh`, [charmbracelet/x/vt](https://github.com/charmbracelet/x) (server-side terminal emulator), SQLite ([modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), pure-Go, no CGO).
- **Frontend:** Next.js (App Router) + React 19, Tailwind CSS v4, [xterm.js](https://xtermjs.org/), [Recharts](https://recharts.org/), [lucide-react](https://lucide.dev/).
- **Edge:** [Caddy](https://caddyserver.com/) reverse proxy (handles WebSocket upgrades out of the box).

```
┌────────────┐     ┌──────────────┐     ┌─────────────┐      SSH / SFTP
│  Browser   │ ──▶ │ Caddy :80    │ ──▶ │  Next.js     │      ┌──────────┐
│ (xterm.js) │     │  /ws/* /api  │     │  frontend    │      │   VPS 1  │
└────────────┘     └──────┬───────┘     └─────────────┘      ├──────────┤
                          │                                   │   VPS 2  │
                          └────────────▶ ┌─────────────┐ ────▶├──────────┤
                                         │ Go backend  │      │   ...    │
                                         │  + SQLite   │      └──────────┘
                                         └─────────────┘
```

---

## Quick start

> Requires Docker + Docker Compose.

```bash
git clone https://github.com/wsprfme/sloop.git
cd sloop

# 1. Create your env file
cp .env.example .env

# 2. Generate the two secrets (each must be 64 hex chars)
openssl rand -hex 32   # paste into JWT_SECRET
openssl rand -hex 32   # paste into ENCRYPTION_KEY

# 3. Edit .env: set ADMIN_PASSWORD, JWT_SECRET, ENCRYPTION_KEY
nano .env

# 4. Build and run
docker compose up -d --build
```

Open **http://localhost** and log in with `ADMIN_USERNAME` / `ADMIN_PASSWORD`.
If port 80 is taken, set `HTTP_PORT=8090` in `.env` and browse to `http://localhost:8090`.

> ⚠️ **Back up your `.env`.** If you lose `ENCRYPTION_KEY`, every saved credential becomes undecryptable and you'll have to re-enter them. See [Troubleshooting](#troubleshooting).

---

## Updating

Sloop runs additive, idempotent database migrations on startup, so upgrading keeps your data:

```bash
cd sloop
git pull
docker compose up -d --build
```

Your servers, credentials, and settings live in the `manages-data` Docker volume and survive rebuilds. New columns/tables are created automatically on the next start — no manual migration steps.

---

## Configuration

All configuration is via environment variables (the `.env` file is read by Docker Compose).

| Variable | Service | Required | Default | Description |
|----------|---------|----------|---------|-------------|
| `ADMIN_USERNAME` | backend | no | `admin` | Login username. |
| `ADMIN_PASSWORD` | backend | yes\* | — | Plaintext admin password; hashed with bcrypt at startup. |
| `ADMIN_PASSWORD_HASH` | backend | yes\* | — | Pre-computed bcrypt hash (use instead of `ADMIN_PASSWORD`). |
| `JWT_SECRET` | backend | **yes** | — | Secret for signing session tokens. `openssl rand -hex 32`. |
| `ENCRYPTION_KEY` | backend | **yes** | — | AES-256 key for credential encryption. Must be **exactly 64 hex chars** (32 bytes). |
| `HTTP_PORT` | caddy | no | `80` | Host port the panel is served on. Change it if 80 is in use. |
| `LISTEN_ADDR` | backend | no | `:8080` | Backend bind address. |
| `DATABASE_PATH` | backend | no | `/data/manages.db` | SQLite database path (persisted in a Docker volume). |
| `GO_BACKEND_URL` | frontend | no | `http://backend:8080` | Where the frontend proxies API/WS calls. |

\* You must provide **either** `ADMIN_PASSWORD` **or** `ADMIN_PASSWORD_HASH`.

To generate a bcrypt hash without exposing a plaintext password:

```bash
htpasswd -bnBC 10 "" 'your-password' | tr -d ':\n' | sed 's/$2y/$2a/'
```

---

## Usage notes

- **Add a VPS:** click **+ VPS** in the sidebar. Enter host/port/user, then either type a credential or pick a **saved credential** from the dropdown. Optionally name it under "Simpan credential" to reuse it later. Set a **Group** to organize the sidebar.
- **Reusable credentials:** click the **🔑** button in the sidebar to manage saved credentials (add/delete). Handy when many servers share one key (e.g. an AWS EC2 key pair).
- **Duplicate a server:** hover a server in the sidebar and click the **copy** icon — it clones the entry (credential included) so you only change the host.
- **Terminal:** open a server → multiple tabs, each a live SSH session. **Double-click a tab to rename it.** Leave and return — it reattaches cleanly.
- **Mobile:** the key bar appears automatically on touch devices. Tap **⌨️** to open Sloop's **built-in keyboard** (the native OS keyboard is never used). Use **A−/A+** if a full-screen app doesn't fit.
- **Files:** drag files onto the table to upload; use the row actions to download/rename/delete.
- **Firewall:** editing UFW rules can lock you out — Sloop warns you, but **always keep port 22 open**.

---

## Security

Sloop is designed to be exposed to your private network or behind a trusted tunnel. Before exposing it to the public internet:

1. **Serve it over HTTPS.** Point a domain at the host and let Caddy issue a certificate (replace `:80` in the `Caddyfile` with your domain). Browsers also gate `crypto.randomUUID` and other APIs to *secure contexts* — HTTPS avoids a whole class of issues. Sloop ships a fallback so it still works over plain HTTP/LAN.
2. **Use a strong `ADMIN_PASSWORD`** and a unique `JWT_SECRET`.
3. **Guard `ENCRYPTION_KEY`** like a password. It is the only thing that can decrypt your stored SSH credentials.
4. Logins are rate-limited to **5 attempts per 15 minutes** per IP.
5. SSH host keys are pinned on first connect; a changed fingerprint is recorded.

---

## Development

Run the two services locally without Docker:

```bash
# Backend (terminal 1)
cd backend
export JWT_SECRET=$(openssl rand -hex 32)
export ENCRYPTION_KEY=$(openssl rand -hex 32)
export ADMIN_PASSWORD=changeme
go run ./cmd/server          # listens on :8080

# Frontend (terminal 2)
cd frontend
export GO_BACKEND_URL=http://localhost:8080
npm install
npm run dev                  # http://localhost:3000
```

Run the tests:

```bash
cd backend  && go test ./...
cd frontend && npm test && npm run lint
```

### Project structure

```
.
├── backend/                 # Go API, SSH/SFTP, terminal session manager
│   ├── cmd/server/          # entrypoint
│   └── internal/
│       ├── api/             # HTTP handlers + router
│       ├── auth/            # JWT, bcrypt, rate limiting
│       ├── crypto/          # AES-256-GCM credential encryption
│       ├── metrics/         # CPU/mem/disk collectors
│       ├── process/         # ps/systemd/ufw parsing
│       ├── sftp/            # file operations
│       ├── ssh/             # SSH client
│       ├── store/           # SQLite store + migrations
│       └── terminal/        # VT emulator, session registry, WS handlers
├── frontend/                # Next.js app (dashboard, terminal, files, metrics)
├── Caddyfile                # reverse proxy
└── docker-compose.yml
```

---

## Troubleshooting

<details>
<summary><b>Backend container is "unhealthy" / crash loops with <code>JWT_SECRET is required</code> or <code>ENCRYPTION_KEY is required</code></b></summary>

The backend refuses to start without its secrets. Compose will also warn `The "JWT_SECRET" variable is not set`. Make sure your `.env` exists in the project root and defines `JWT_SECRET`, `ENCRYPTION_KEY`, and `ADMIN_PASSWORD`, then `docker compose up -d` and check `docker compose logs backend`.
</details>

<details>
<summary><b><code>Bind for 0.0.0.0:80 failed: port is already allocated</code> (Caddy won't start)</b></summary>

Another service (often another Caddy/nginx) already owns port 80. Set `HTTP_PORT` in `.env` to a free port and restart:

```bash
echo "HTTP_PORT=8090" >> .env
docker compose up -d
```
Then browse to `http://localhost:8090`.
</details>

<details>
<summary><b><code>crypto.randomUUID is not a function</code> when opening the panel from another device</b></summary>

`crypto.randomUUID` only exists in a **secure context** (HTTPS or `localhost`). Over plain HTTP from another machine the browser doesn't expose it. Sloop includes a UUID fallback so it works anyway — if you still hit this, rebuild the frontend. For production, **serve over HTTPS**.
</details>

<details>
<summary><b>A saved credential / server suddenly stops working ("credential error")</b></summary>

Credentials are encrypted with `ENCRYPTION_KEY`. If that key **changed** (e.g. you regenerated `.env`, or the container was recreated without the original key), existing encrypted values can no longer be decrypted. Fix: restore the original `ENCRYPTION_KEY`, or re-enter the affected credential. Never rotate `ENCRYPTION_KEY` without re-saving everything that used it.
</details>

<details>
<summary><b>Terminal looks garbled after reattaching</b></summary>

Fixed: Sloop runs a server-side terminal emulator and reconstructs a clean screen on reattach. If you see garbage, you're on an old build — `docker compose up -d --build`.
</details>

<details>
<summary><b>Typing doubles every character (<code>a</code> → <code>aa</code>)</b></summary>

Fixed: this was caused by a second WebSocket attaching to the same session. Rebuild to the latest — `docker compose up -d --build`.
</details>

<details>
<summary><b>On iPhone/Android, <code>htop</code> (or another TUI) is cut off and won't scroll</b></summary>

Full-screen apps use the *alternate screen* which can't scroll — the view must simply fit. Sloop refits the terminal on rotation, keyboard show/hide, and layout changes. If it's still tight on a small screen, tap **A−** in the key bar to shrink the font so more rows/columns fit. Rotating to landscape also helps.
</details>

<details>
<summary><b>The phone keyboard pops up / I can't type on mobile</b></summary>

Sloop ships its **own** on-screen keyboard, so the native OS keyboard is intentionally never used (tapping the terminal won't open it). Tap the **⌨️** button in the key bar to open the built-in keyboard, with `123`/`#+=` for digits and symbols. Special keys (Ctrl, arrows, `^C`, …) live in the key bar.
</details>

<details>
<summary><b>The page scrolls or reloads when I swipe the terminal on mobile</b></summary>

Fixed: the viewport is locked (no pull-to-refresh) and scrolling is contained to the terminal's own scrollback. If you still see it, rebuild to the latest.
</details>

<details>
<summary><b>Terminal tabs don't sync between devices</b></summary>

Tab sync uses a WebSocket at `/ws/terminals`. Your reverse proxy must forward WebSocket upgrades. The bundled `Caddyfile` already proxies `/ws/*` to the backend. The registry is **in-memory** — restarting the backend clears all live sessions by design.
</details>

<details>
<summary><b>"Connection failed" when adding or opening a VPS</b></summary>

Check that the host/port are reachable from the Sloop host, the SSH server allows your auth method (password vs key), the credential is correct, and no firewall blocks the path. Try `ssh user@host -p port` from the Sloop machine to confirm.
</details>

<details>
<summary><b>"permission denied" in the file manager</b></summary>

The SSH user lacks read/write permission on that path. Sloop surfaces the real SFTP error. Use a user with appropriate rights, or navigate to a writable directory.
</details>

<details>
<summary><b>"too many login attempts"</b></summary>

Brute-force protection locks an IP after 5 failed logins for 15 minutes. Wait it out, or restart the backend to clear the in-memory counter.
</details>

<details>
<summary><b>Metrics are empty or partial</b></summary>

Metrics are parsed from standard Linux tools (`top`, `free`, `df`, `uptime`). On minimal/non-Linux targets some may be missing. Ensure they exist on the remote host.
</details>

<details>
<summary><b>Start over from scratch (⚠️ destroys all data)</b></summary>

```bash
docker compose down -v   # removes the volume → wipes the SQLite DB, servers, and credentials
```
This is irreversible. Only use it when you want a clean slate.
</details>

---

## Roadmap

- [ ] Sessions that survive a backend restart (persisted + reconnect)
- [ ] Multi-user accounts with role-based access
- [ ] In-browser text/code editor for files
- [ ] 2FA (TOTP)
- [ ] Docker container management per server

Have an idea? Open an issue.

---

## Contributing, criticism & suggestions

This is an early, opinionated project and **feedback is genuinely wanted** — what's confusing, what's missing, what you'd never use. Open a [GitHub issue](https://github.com/wsprfme/sloop/issues) for bugs or feature requests. PRs welcome; please run the tests (`go test ./...`, `npm test`, `npm run lint`) before submitting.

---

## License

[MIT](LICENSE) — do what you like, no warranty.
