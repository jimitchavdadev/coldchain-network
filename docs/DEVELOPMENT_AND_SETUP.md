# Development and Setup — ColdChain Network: Multi-Party Shipment Integrity (L06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Environment Variables (`.env.example`)
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `POSTGRES_DB`
- `DATABASE_URL`
- `API_PORT`
- `WEB_PORT`

## 2. Setup Instructions (from `README.md`)
# ColdChain Network — Multi-Party Shipment Integrity

ColdChain Network (`L06`) coordinates temperature-sensitive shipments across carriers, hubs, and storage facilities with TimescaleDB custody ledgers, cryptographic handover signatures, and temperature excursion escalation.

## Quick Start

1. Start TimescaleDB:
   ```bash
   cp .env.example .env
   docker compose -f docker-compose.yml -f docker-compose.host.yml up -d
   ```
2. Run Go backend (`http://127.0.0.1:14606`):
   ```bash
   set -a && source .env && set +a
   cd backend && go run .
   ```
3. Build & run SvelteKit frontend (`http://127.0.0.1:13606`):
   ```bash
   cd frontend && npm install && npm run build && npm run preview
   ```

