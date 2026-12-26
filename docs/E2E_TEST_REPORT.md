# FeatureControl — End-to-End Test Report

- **Backend:** Go `1.24` (`127.0.0.1:14806`) + PostgreSQL 16 (`127.0.0.1:16206`)
- **Frontend:** SvelteKit 2 / Svelte 5 (`vite preview` on `127.0.0.1:13806`)
- **Playwright (`frontend/e2e/featurecontrol.spec.ts`):** `2 passed (6.7s)`
  1. Full lifecycle: create flag -> reload persistence -> evaluate (`TARGET_SEGMENT_MATCH`) -> kill switch toggle -> reload (`KILLED`) -> evaluate (`KILL_SWITCH_OFF`) -> search -> delete -> reload -> responsive checks (`1280x800`, `768x1024`, `375x812`) with zero overflow, console errors, or page errors.
  2. Validation error alert on invalid `flag_key`.
- **Screenshots:** `docs/assets/screenshots/{dashboard,tablet-dashboard,mobile-dashboard}.png`.
