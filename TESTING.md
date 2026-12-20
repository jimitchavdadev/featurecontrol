# FeatureControl — Testing Guide

- Backend Go: `cd backend && go test -v ./...` (`1 passed`)
- Frontend Build & E2E: `cd frontend && npx svelte-kit sync && npm run build && npx playwright test --reporter=list` (`1 passed (929ms)`)
