# System Architecture — ColdChain Network: Multi-Party Shipment Integrity (L06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Architectural Style
ColdChain Network: Multi-Party Shipment Integrity follows a decoupled client-server architecture with a dedicated API backend, persistent datastore(s), and an interactive frontend client.

## 2. High-Level Architecture Diagram
```mermaid
flowchart LR
    User["User / Operator"] --> UI["Frontend Client (@playwright/test, @sveltejs/adapter-auto, @sveltejs/kit)"]
    UI -->|HTTP / JSON| API["Backend Service (github.com/jackc/pgpassfile, github.com/jackc/pgservicefile, github.com/jackc/puddle/v2)"]
    API --> DB["Data Store (timescale/timescaledb:latest-pg16)"]
```

## 3. Component Responsibilities
- **Frontend:** Located in `frontend/src/routes/+page.svelte`, handles user workflows, forms, and live API state rendering.
- **Backend API:** Exposes REST/HTTP endpoints (3 detected) and executes domain logic.
- **Database & Infrastructure:** Provisioned via `docker-compose.yml` (timescale/timescaledb:latest-pg16).

## 4. Error Handling & Recovery
- Input validation errors return HTTP `400` / `422` JSON responses.
- Database schema initialization is idempotent on startup or migration execution.
