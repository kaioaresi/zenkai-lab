# Validation results

| Date | Environment | Command | Result | Notes |
|---|---|---|---|---|
| 2026-07-12 | Native Node 26.4.0 | `npm ci` | Pass | 222 packages installed from lockfile |
| 2026-07-12 | Native Node 26.4.0 | `npm run verify` | Pass | lint, types, 3 app tests, 2 validator tests, build, 20-section check |
| 2026-07-12 | Docker Node 24.17.0 | `docker-compose up --build -d` | Pass | Image built from clean dependency install; app healthy |
| 2026-07-12 | Docker Node 24.17.0 | `curl /health` and `/` | Pass | `{"status":"ok"}` and foundation metadata |
| 2026-07-12 | Docker cleanup | `docker-compose down --volumes --remove-orphans` | Pass | Container and network removed |

Observed limitation: this workstation provides legacy `docker-compose`; `docker compose` plugin was unavailable. Both syntaxes remain documented by platform, with the executed evidence above.
