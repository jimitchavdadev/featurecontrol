# FeatureControl — Feature Flag & Progressive Rollout Platform

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go)
![SvelteKit](https://img.shields.io/badge/SvelteKit-2-FF3E00?style=flat-square&logo=svelte)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql)
![Playwright](https://img.shields.io/badge/Playwright-E2E-2EAD33?style=flat-square)

FeatureControl (`D06`) is a full-stack feature-flag registry, deterministic user-bucketing evaluator, progressive rollout manager, and kill-switch audit platform built with Go (`pgx/v5`), PostgreSQL 16, and SvelteKit 2 (Svelte 5 runes).

## Table of Contents
- [Problem & Value Proposition](#problem--value-proposition)
- [Implemented Features](#implemented-features)
- [Application Screenshots](#application-screenshots)
- [System Architecture](#system-architecture)
- [Database & API Overview](#database--api-overview)
- [Local Setup & Running](#local-setup--running)
- [Testing & Verification Results](#testing--verification-results)
- [Known Limitations & Roadmap](#known-limitations--roadmap)
- [Documentation Index](#documentation-index)

## Problem & Value Proposition
Decouples code deployments from feature releases by providing instant kill-switch toggles, deterministic FNV-1a percentage rollouts, target-segment overrides, and an immutable PostgreSQL audit trail.

## Implemented Features
- **Flag Registry & Search:** List, search by key/description/segment, create/upsert, and delete flags.
- **Deterministic Evaluation (`EvaluateFlagForUser`):** Evaluates kill switch -> target segment match -> FNV-1a hash `(flag_key:user_key) % 100 < rollout_pct`.
- **Transactional Kill Switch & Audit Trail:** Instant `ENABLED`/`KILLED` toggle persisted atomically with `flag_audit_log`.
- **Live Flag Evaluator UI:** Interactive simulator to test user keys and segments against live flags.

## Application Screenshots

| Screenshot | What It Demonstrates | Verification |
|---|---|---|
| `docs/assets/screenshots/dashboard.png` | Live Flag Registry, Create/Update form, Flag Evaluator, and Audit Log | `featurecontrol.spec.ts` |
| `docs/assets/screenshots/mobile-dashboard.png` | Responsive mobile (`375x812`) layout with zero horizontal overflow | `featurecontrol.spec.ts` |

![FeatureControl Desktop Dashboard](docs/assets/screenshots/dashboard.png)

<details>
<summary>Tablet & Mobile Responsive Views</summary>

![FeatureControl Mobile Dashboard](docs/assets/screenshots/mobile-dashboard.png)

</details>

## System Architecture
```mermaid
flowchart LR
    UI["SvelteKit 2 / Svelte 5 UI (:13806)"] -->|HTTP / JSON| API["Go 1.24 HTTP API (:14806)"]
    API -->|pgx/v5 Pool| DB["PostgreSQL 16 (:16206)"]
```

## Database & API Overview
- **Tables:** `feature_flags` (`id`, `flag_key` UNIQUE, `description`, `enabled`, `rollout_pct` CHECK 0..100, `target_segment`), `flag_audit_log` (`id`, `flag_key`, `action`, `created_at`).
- **Endpoints:** `GET /api/health`, `GET /api/flags/overview?search=`, `POST /api/flags`, `POST /api/flags/{id}/toggle`, `DELETE /api/flags/{id}`, `GET /api/flags/evaluate?flag_key=&user_key=&segment=`.

## Local Setup & Running
1. Start PostgreSQL and configure environment:
   ```bash
   cp .env.example .env
   docker compose -f docker-compose.yml -f docker-compose.host.yml up -d
   ```
2. Run Go backend (`http://127.0.0.1:14806`):
   ```bash
   set -a && source .env && set +a
   cd backend && go run .
   ```
3. Build & preview SvelteKit frontend (`http://127.0.0.1:13806`):
   ```bash
   cd frontend && npm install && npm run build && npm run preview
   ```

## Testing & Verification Results
- **Go Unit & PostgreSQL Integration (`cd backend && go test -v ./...`):** 3/3 passed (`TestEvaluateFlagForUser`, `TestValidateFlagInput`, `TestPostgresFlagsIntegration`).
- **Frontend Build (`cd frontend && npm run build`):** Passed.
- **Playwright Browser E2E (`cd frontend && npx playwright test`):** 2/2 passed (6.7s) against live Go API + PostgreSQL + SvelteKit preview.

## Known Limitations & Roadmap
- Operates as an unauthenticated local operator console; JWT/RBAC and rate limiting are planned for multi-user environments.
- Evaluates flags directly against PostgreSQL; an in-memory/Redis read-through cache is planned for high-QPS SDK reads.

## Documentation Index
- [Audit Report](docs/AUDIT_REPORT.md) · [Feature Matrix](docs/FEATURE_VERIFICATION_MATRIX.md) · [Defect Register](docs/DEFECT_REGISTER.md) · [E2E Report](docs/E2E_TEST_REPORT.md) · [Security Audit](docs/SECURITY_AUDIT.md) · [Code Quality](docs/CODE_QUALITY_REPORT.md) · [Remediation](docs/REMEDIATION_REPORT.md) · [Final Quality Gate](docs/FINAL_QUALITY_REPORT.md)

## License

Copyright 2026 Jimit Chavda. Licensed under the [Apache License, Version 2.0](LICENSE).
