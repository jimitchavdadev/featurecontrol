# FeatureControl — Security Audit

| Area | Control Implemented | Verification |
|---|---|---|
| SQL Injection | Parameterized `$1..$n` queries via `pgx/v5` | Code review + `TestPostgresFlagsIntegration` |
| Input Validation | Regex `flagKeyPattern`, bounds `0..100` on `rollout_pct`, `MaxBytesReader` (32 KiB) | `TestValidateFlagInput` |
| CORS & Timeouts | Env-configured `CORS_ORIGIN` allowlist; `ReadHeaderTimeout: 5s`, `WriteTimeout: 15s` | `main.go`, `handlers.go` |
| Secrets | `.env` gitignored; `.env.example` template provided | `git status` |

**Remaining Scope Note:** No user authentication/RBAC is implemented (single-tenant local dev scope); add JWT/API-key auth and rate limiting before external exposure.
