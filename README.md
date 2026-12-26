# ColdChain Network — Multi-Party Shipment Integrity

ColdChain Network records multi-party chain-of-custody handovers into a **TimescaleDB** hypertable, computes temperature excursions (`< 2.0°C` or `> 8.0°C`), and generates deterministic SHA-256 handover signatures using **Go 1.24**, **PostgreSQL 16 / TimescaleDB**, and **SvelteKit**.

## Screenshots

| Custody Ledger & Handover Signing (`1280x800`) | Mobile Layout (`390x844`) |
|---|---|
| ![ColdChain Dashboard](docs/assets/screenshots/dashboard.png) | ![ColdChain Mobile](docs/assets/screenshots/mobile-dashboard.png) |

## API & Data Model

- **Hypertable:** `custody_events` (partitioned on `recorded_at`)
- **Endpoints (`/api`):**
  - `GET /health` — Verifies database connectivity (`503` if DB unreachable)
  - `GET /custody/overview?shipment_code=...` — Returns metrics and filtered custody events
  - `POST /custody/handover` — Validates fields and temperature range (`-80°C..60°C`), flags excursions, and stores SHA-256 signature hash

## Local Setup & Testing

```bash
cp .env.example .env
docker compose -f docker-compose.yml -f docker-compose.host.yml up -d

cd backend && go run .
# Second terminal:
cd ../frontend && npm install && npm run dev
```

- **Go Tests (`2/2` passed):** `cd backend && go test -v ./...`
- **SvelteKit Build:** `cd frontend && npx svelte-kit sync && npm run build`
- **Playwright E2E (`1/1` passed):** `cd frontend && npx playwright test --reporter=list`

## Known Limitations

- No authentication/authorization layer and permissive CORS (`*`) for local demo use.
- Handover signatures are SHA-256 digests of handover metadata rather than asymmetric PKI signatures.

## License

Copyright 2026 Jimit Chavda. Licensed under the [Apache License, Version 2.0](LICENSE).
