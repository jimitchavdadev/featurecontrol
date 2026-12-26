# FeatureControl — Defect Register

| ID | Priority | Feature | Description | Root Cause | Remediation Applied | Verification | Status |
|---|---|---|---|---|---|---|---|
| FC-001 | P1 | Upsert Logic | Updating an existing `flag_key` ignored `description` & `target_segment` | `ON CONFLICT` only updated `rollout_pct` & `enabled` | Updated `ON CONFLICT` clause in `repo.go` | `TestPostgresFlagsIntegration` | Closed |
| FC-002 | P1 | Error Handling | `handleKillSwitch` returned `500` on missing flag ID | `pgx.ErrNoRows` not mapped to `404` | Mapped to `ErrFlagNotFound` -> `404` | `TestPostgresFlagsIntegration` | Closed |
| FC-003 | P1 | Input Validation | Accepted empty `flag_key` and `rollout_pct` outside `0..100` | No validator on `POST /api/flags` | Added `ValidateFlagInput` (`400 Bad Request`) | `TestValidateFlagInput`, Playwright | Closed |
| FC-004 | P1 | Missing UI | `/api/flags/evaluate` had no UI; no delete or search in SvelteKit | Incomplete frontend | Added `FlagEvaluator.svelte`, search, delete, error alerts | `featurecontrol.spec.ts` | Closed |
| FC-005 | P2 | Responsive CSS | Mobile `375px` viewport overflowed horizontally | Grid item lacked `min-width: 0` | Added `min-width: 0` to `.panel` | Playwright viewport check | Closed |
| FC-006 | P2 | Code Quality | `backend/main.go` was 204 lines (>200 limit) | Monolithic file | Split into `main.go`, `flags.go`, `repo.go`, `handlers.go` | `wc -l` <= 184 | Closed |
| FC-007 | P2 | Security | Hardcoded `*` CORS, no body limit or server timeouts | Default `http.ListenAndServe` | Added `CORS_ORIGIN` env, `MaxBytesReader`, HTTP timeouts | Code review | Closed |
