# Codebase Guide — FeatureControl: Feature Release Management (D06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Directory & File Inventory
Total tracked source/config files (excluding `node_modules`, `.next`, `.git`, build caches): **23**

```text
.env
.env.example
.gitignore
CHANGELOG.md
PROJECT_STATUS.md
README.md
TESTING.md
docker-compose.host.yml
docker-compose.yml
backend/flags.go
backend/flags_test.go
backend/go.mod
backend/go.sum
backend/main.go
frontend/package-lock.json
frontend/package.json
frontend/playwright.config.ts
frontend/svelte.config.js
frontend/tsconfig.json
frontend/vite.config.ts
frontend/e2e/featurecontrol.spec.ts
frontend/src/app.html
frontend/src/routes/+page.svelte
```

## 2. Entry Points & Key Files
- **Frontend entry/pages:**
- `frontend/src/routes/+page.svelte`
- **Test suites:**
- `backend/flags_test.go`
- `frontend/e2e/featurecontrol.spec.ts`

## 3. Dependency Management
- **Backend packages:** github.com/jackc/pgpassfile, github.com/jackc/pgservicefile, github.com/jackc/puddle/v2, golang.org/x/crypto, golang.org/x/sync, golang.org/x/text
- **Frontend packages:** @playwright/test, @sveltejs/adapter-auto, @sveltejs/kit, @sveltejs/vite-plugin-svelte, svelte, typescript, vite
