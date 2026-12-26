# FeatureControl — Feature Verification Matrix

| Feature | Requirement | UI | Backend | Database | Tests | Verification | Result | Evidence |
|---|---|---|---|---|---|---|---|---|
| Health Check | Verify API & PostgreSQL connectivity | N/A | `GET /api/health` | `pool.Ping` + flag count | `TestPostgresFlagsIntegration` | Live HTTP + Go test | Pass | `{"status":"ok","database":"connected"}` |
| Flag Registry & Search | List flags & audit log; filter by key/description/segment | `+page.svelte` | `GET /api/flags/overview?search=` | `feature_flags`, `flag_audit_log` | `featurecontrol.spec.ts` | Playwright E2E + reload | Pass | Filtered row verified |
| Create / Update Flag | Validate key/description/rollout/segment; upsert all fields | `+page.svelte` | `POST /api/flags` | `UpsertFlag` tx | `TestValidateFlagInput`, `featurecontrol.spec.ts` | Playwright E2E + 400 check | Pass | Invalid key `400` alert; valid persisted |
| Kill Switch Toggle | Toggle `enabled` state and record audit log; 404 on missing | `+page.svelte` | `POST /api/flags/{id}/toggle` | `ToggleKillSwitch` tx | `TestPostgresFlagsIntegration`, `featurecontrol.spec.ts` | Playwright E2E + reload | Pass | `KILLED` persisted across reload |
| Flag Evaluator | Deterministic FNV-1a bucket & segment evaluation | `FlagEvaluator.svelte` | `GET /api/flags/evaluate` | `GetByKey` | `TestEvaluateFlagForUser`, `featurecontrol.spec.ts` | Playwright E2E | Pass | `TARGET_SEGMENT_MATCH` & `KILL_SWITCH_OFF` |
| Delete Flag | Remove flag and log `DELETED` audit event | `+page.svelte` | `DELETE /api/flags/{id}` | `DeleteFlag` tx | `TestPostgresFlagsIntegration`, `featurecontrol.spec.ts` | Playwright E2E + reload | Pass | Removed from DOM & DB |
