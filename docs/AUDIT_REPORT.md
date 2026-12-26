# FeatureControl — Independent Software Engineering Audit Report

**Audit Date:** 2026-12-26  
**Branch:** `audit/remediation`  
**Baseline Commit:** `266eab7` (`main`)

## 1. Executive Summary
FeatureControl (`D06`) had real PostgreSQL persistence via `pgx/v5`, but independent code inspection revealed several functional, validation, and architectural defects:
- **Source-File Size Violation:** `backend/main.go` was 204 lines (exceeding the 200-line guideline).
- **Upsert Bug:** `ON CONFLICT (flag_key) DO UPDATE` only updated `rollout_pct` and `enabled`, silently ignoring changes to `description` and `target_segment`.
- **Missing Input Validation & Wrong Status Codes:** Accepted empty `flag_key` and out-of-range `rollout_pct` (`<0` or `>100`); `handleKillSwitch` returned HTTP `500` instead of `404` on nonexistent flag IDs; `handleEvaluate` did not enforce `GET` or require `flag_key`.
- **Disconnected Backend Feature:** `/api/flags/evaluate` existed in Go with no UI component in SvelteKit.
- **Incomplete UI & Tests:** No flag deletion, no search/filter, silent fetch failures, and Playwright E2E only clicked `Save Flag` with prefilled inputs without testing reload persistence, kill switch, evaluation, or error handling.

## 2. Remediation Summary
- Split backend into `main.go` (49 lines), `flags.go` (67 lines), `repo.go` (184 lines), and `handlers.go` (177 lines).
- Fixed `UpsertFlag` SQL, added `ValidateFlagInput`, transactional `ToggleKillSwitch` & `DeleteFlag`, proper `400`/`404`/`405` responses, `MaxBytesReader`, and env-driven `CORS_ORIGIN`.
- Modularized SvelteKit 5 UI (`api.ts`, `types.ts`, `FlagEvaluator.svelte`, `+page.svelte` <= 184 lines) with live flag evaluation, search, delete, and accessible error/status banners.
- Expanded Go unit+integration tests (`3/3` passing) and Playwright E2E (`2/2` passing across desktop/tablet/mobile).
