# Development and Setup — FeatureControl: Feature Release Management (D06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Environment Variables (`.env.example`)
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `POSTGRES_DB`
- `DATABASE_URL`
- `API_PORT`
- `WEB_PORT`

## 2. Setup Instructions (from `README.md`)
# FeatureControl — Feature Release Management

FeatureControl (`D06`) manages feature flag registries, segment targeting rules, deterministic FNV-1a percentage rollouts, instant kill switches, and immutable audit logs.

## Quick Start

1. Start PostgreSQL:
   ```bash
   cp .env.example .env
   docker compose -f docker-compose.yml -f docker-compose.host.yml up -d
   ```
2. Run Go backend (`http://127.0.0.1:14806`):
   ```bash
   set -a && source .env && set +a
   cd backend && go run .
   ```
3. Build & run SvelteKit frontend (`http://127.0.0.1:13806`):
   ```bash
   cd frontend && npm install && npm run build && npm run preview
   ```

