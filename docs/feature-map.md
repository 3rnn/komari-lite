# Feature map

The keep list for komari-lite, from the user's point of view. A feature that is not here is a deletion candidate.
Status `keep` is the product. Status `review` is a reduction candidate awaiting the owner's decision;
change a row's status only on the owner's instruction, and delete the row in the same PR that removes the feature.

Each row says how a user reaches the feature and what evidence proves it works.

## Public dashboard (Glass theme)

| Feature | Status | Path | Proof |
|---|---|---|---|
| Overview: nodes online, total traffic, asset value | keep | `/` | Summary shows `N / M` online that matches `/api/nodes`, no console errors |
| Realtime throughput chart and top-throughput ranking | keep | `/` | Live samples appear within one report interval of an online Agent |
| Node list and card views, search | keep | `/` → List / Cards, "Find a node" | Every node in `/api/nodes` renders; search filters by name |
| Node detail: load history and ping history | keep | `/instance/<uuid>` | Charts render from `/api/records/load` and `/api/records/ping` |
| Light and dark theme, Simplified Chinese and English | keep | `/` header toggle | Toggle persists across reload |

## Admin

| Feature | Status | Path | Proof |
|---|---|---|---|
| First-run install | keep | `/install` | Fresh data dir reaches login; no password printed in logs |
| Password login, logout, sessions | keep | `/admin`, `/admin/settings/account-security` | Login sets session cookie; `/api/me` identifies the user; logout invalidates it |
| Two-factor authentication | keep | `/admin/settings/account-security` | Enable, login with code, disable requires current code |
| OAuth login (generic OIDC, GitHub, QQ) | review | No admin UI; backend routes `/api/oauth*`, `/api/admin/settings/oidc` only | OAuth round trip binds an account |
| Dashboard | keep | `/admin` | Panels load from `/api/admin/dashboard` |
| Nodes: add, edit, remove, order, token, install command | keep | `/admin/servers` | New node gets a pinned `install.sh` command; Agent connects and reports |
| Node billing, price tags, traffic allowance and calibration | review | `/admin/servers` edit dialog | Values round-trip and show on `/` |
| Ping tasks | keep | `/admin/ping` | Task results reach `/api/records/ping` |
| AI monitoring (Hermes usage collector) | review | `/admin/ai-monitoring` | Overview loads; collection is off by default |
| Notification channels | keep | `/admin/settings/notification` | Test message is delivered |
| JavaScript message-sender scripts | review | `/admin/settings/notification` | Script channel sends a test message |
| Alerts: offline, load, traffic report, ping loss | keep | `/admin/notification/*` | Triggered alert sends exactly one notification |
| Theme management | review | `/admin/theme_managed` | Glass settings save and apply on `/` |
| Site settings, favicon | keep | `/admin/settings/site` | Title and favicon change on `/` |
| Dashboard settings | keep | `/admin/settings/dashboard` | Settings persist and apply |
| Data storage: retention, database size, vacuum | keep | `/admin/settings/metrics` | Size reported; retention change persists |
| Metrics on MySQL or PostgreSQL | review | `/admin/settings/metrics` | Panel runs against the external database |
| In-panel HTTPS certificates | review | No admin UI; backend routes `/api/admin/settings/https*` only. A reverse proxy terminates TLS in practice | Certificate reload serves TLS |
| GeoIP database update | review | `/admin/settings/general` | `/api/admin/test/geoip` resolves an address |
| Backup download and restore | keep | `/admin/settings/site` | Downloaded backup restores on a fresh instance |
| Audit log | keep | `/admin/logs` | Login and settings changes appear |

## Agent and operations

| Feature | Status | Path | Proof |
|---|---|---|---|
| Agent install (Linux `install.sh`, Windows `install.ps1`) pinned to the release tag | keep | Admin node install command | Fresh host installs the matching version and reports |
| Agent metrics: CPU, memory, disk, network, traffic, uptime | keep | `/api/clients/report`, `/api/clients/v2/rpc` | Values on `/` match the host |
| Agent ping task execution | keep | `/api/clients/ping/*` | Results appear for the node |
| Fresh install (`deploy/komari-oneclick.py`) | keep | Release asset | Clean Debian VM reaches first-run |
| Safe upgrade with rollback (`update-komari.sh`, `deploy/safe_upgrade.py`) | keep | Release asset | `--dry-run` passes; upgrade preserves data; failed health check rolls back |
| Legacy compatibility controllers (`deploy/komari-compat-v1019.py`, `deploy/compat/`) | review | Release asset | Upgrade from a v1.0.19 layout succeeds |
| MJPEG live image endpoint | review | `/api/mjpeg_live` | Not used by the admin UI or Glass |
