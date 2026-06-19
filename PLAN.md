# BindX — Implementation Plan & Progress

> Last updated: 2026-06-12

---

## Current State

**Phase:** Pre-MVP — Phase 2 Complete

### Completed — Phase 0 (Foundation)
- [x] Project scaffolding (`go.mod`, `cmd/main.go`)
- [x] JSend response library (`pkg/jsend/`) — 7 files, full test coverage
- [x] Configuration loading (`pkg/config/`) — TOML-based with defaults
- [x] Database layer (`pkg/db/`) — SQLite with migration system
- [x] HTTP server (`pkg/server/`) — Fiber v3, health endpoint, JSend error handler
- [x] Structured logging (`pkg/logging/`) — slog wrapper, JSON/text formats
- [x] `CLAUDE.md` / `mise.toml` — project config

### Completed — Phase 1 (Authentication & Audit)
- [x] User model + DB migration (`pkg/models/`) — users + audit_log tables
- [x] Auth service (`pkg/auth/`) — bcrypt passwords, JWT tokens, login/register
- [x] RBAC model — admin / operator / viewer roles
- [x] Auth middleware — JWT extraction, role enforcement, optional auth
- [x] Audit log system (`pkg/audit/`) — record + query mutations
- [x] Audit middleware — auto-log POST/PUT/PATCH/DELETE
- [x] Server wired — full bootstrap: config → DB → migrations → services → routes
- [x] Audit API endpoints — GET /api/v1/audit, GET /api/v1/audit/:resource/:id

### Completed — Phase 2 (Zone & Record Management)
- [x] Zone model + DB migration (`pkg/models/`) — master/slave/forward/stub
- [x] Record model + DB migration — 10 record types with validation
- [x] Zone CRUD API (`pkg/zones/`) — service + handlers, 17 tests
- [x] Record CRUD API (`pkg/records/`) — scoped under zones, 14 tests
- [x] Routes wired — protected behind auth + audit middleware

### In Progress
- [ ] Nothing yet — Phase 2 complete, ready for Phase 3 (Config Gen & Deploy)

---

## Architecture

```
bindx/
├── cmd/
│   └── main.go
├── pkg/
│   ├── jsend/                     # ✅ JSend response builders
│   ├── config/                    # ✅ YAML config with CLI flags
│   ├── utils/                     # ✅ File/path helpers
│   ├── db/
│   │   ├── db.go                  # ✅ SQLite + migration engine
│   │   └── models/                # ✅ Domain types + scanning
│   │       ├── user.go, zone.go, record.go
│   │       ├── migrations.go
│   │       └── helpers.go
│   └── server/
│       ├── server.go              # ✅ Fiber app, lifecycle
│       ├── health.go, errors.go
│       ├── middleware/
│       │   └── audit.go           # ✅ Cross-cutting audit logger
│       └── module/
│           ├── auth/              # ✅ Auth service, JWT, RBAC
│           ├── audit/             # ✅ Audit recording + query
│           ├── zones/             # ✅ Zone CRUD
│           └── records/           # ✅ Record CRUD
├── frontend/                      # SvelteKit (future)
├── PLAN.md
├── CLAUDE.md
├── go.mod / go.sum
└── mise.toml
```

---

## Implementation Phases

### Phase 0 — Foundation (current)

| # | Task | Status | Dependencies |
|---|------|--------|--------------|
| 0.1 | JSend response library | ✅ Done | — |
| 0.2 | Configuration loading (`pkg/config`) | ✅ Done | — |
| 0.3 | Database layer (`pkg/db`) — SQLite, migratable | ✅ Done | 0.2 |
| 0.4 | HTTP server setup with Fiber (`pkg/server`) | ✅ Done | 0.1, 0.2 |
| 0.5 | Logging setup (structured) | ✅ Done | 0.2 |
| 0.6 | Error handling middleware | ✅ Done | 0.1, 0.4 |

### Phase 1 — Authentication & Audit

| # | Task | Status | Dependencies |
|---|------|--------|--------------|
| 1.1 | User model + DB migration | ✅ Done | 0.3 |
| 1.2 | Auth handlers (login, logout, session) | ✅ Done | 0.4, 1.1 |
| 1.3 | RBAC authorization model | ✅ Done | 1.1 |
| 1.4 | Auth middleware | ✅ Done | 1.2, 1.3 |
| 1.5 | Audit log system (`pkg/audit`) | ✅ Done | 0.3 |
| 1.6 | Audit middleware (log all mutations) | ✅ Done | 1.4, 1.5 |

### Phase 2 — Zone & Record Management

| # | Task | Status | Dependencies |
|---|------|--------|--------------|
| 2.1 | Zone model + DB migration | ✅ Done | 0.3 |
| 2.2 | Record model + DB migration | ✅ Done | 0.3, 2.1 |
| 2.3 | Zone CRUD API | ✅ Done | 0.4, 2.1 |
| 2.4 | Record CRUD API | ✅ Done | 0.4, 2.2 |
| 2.5 | Record type validation | ✅ Done | 2.4 |
| 2.6 | Zone import/export | ⬜ Todo | 2.3 |

### Phase 3 — Configuration Generation & Deployment

| # | Task | Status | Dependencies |
|---|------|--------|--------------|
| 3.1 | BIND config template engine | ⬜ Todo | 2.1, 2.2 |
| 3.2 | `named-checkconf` integration | ⬜ Todo | 3.1 |
| 3.3 | `named-checkzone` integration | ⬜ Todo | 3.1 |
| 3.4 | Deployment pipeline (gen → validate → deploy → reload) | ⬜ Todo | 3.2, 3.3 |
| 3.5 | RNDC integration (reload, status, etc.) | ⬜ Todo | — |

### Phase 4 — Views & ACLs

| # | Task | Status | Dependencies |
|---|------|--------|--------------|
| 4.1 | View model + DB migration | ⬜ Todo | 0.3 |
| 4.2 | View CRUD API | ⬜ Todo | 0.4, 4.1 |
| 4.3 | ACL model + DB migration | ⬜ Todo | 0.3 |
| 4.4 | ACL CRUD API | ⬜ Todo | 0.4, 4.3 |

### Phase 5 — Metrics & Dashboard

| # | Task | Status | Dependencies |
|---|------|--------|--------------|
| 5.1 | Metrics collection from BIND9 stats | ⬜ Todo | 0.4 |
| 5.2 | Metrics aggregation + storage | ⬜ Todo | 0.3, 5.1 |
| 5.3 | Metrics API endpoints | ⬜ Todo | 5.2 |
| 5.4 | Dashboard API (summary stats) | ⬜ Todo | 5.3 |

### Phase 6 — Frontend (SvelteKit)

| # | Task | Status | Dependencies |
|---|------|--------|--------------|
| 6.1 | SvelteKit project scaffold | ⬜ Todo | — |
| 6.2 | Auth UI (login, user management) | ⬜ Todo | 1.x, 6.1 |
| 6.3 | Zone management UI | ⬜ Todo | 2.x, 6.1 |
| 6.4 | Record management UI | ⬜ Todo | 2.x, 6.1 |
| 6.5 | Deployment UI | ⬜ Todo | 3.x, 6.1 |
| 6.6 | Metrics dashboard | ⬜ Todo | 5.x, 6.1 |
| 6.7 | Audit log viewer | ⬜ Todo | 1.5, 6.1 |

---

## Technology Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Language | Go 1.26 | Specified in CLAUDE.md |
| HTTP framework | Fiber | Specified in CLAUDE.md |
| Database | SQLite (primary) | Specified; swappable via config |
| Frontend | SvelteKit | Specified in CLAUDE.md |
| API response format | JSend | Already implemented in `pkg/jsend` |
| Config format | TBD (TOML/YAML) | TBD during Phase 0.2 |
| Auth strategy | TBD (JWT/sessions) | TBD during Phase 1 |

---

## Open Questions

1. **Auth strategy**: JWT vs server-side sessions? (Lean toward JWTs for API-first design)
2. **Config format**: TOML (mise.toml already in use) vs YAML?
3. **DB migration tool**: golang-migrate? Atlas? Custom?
4. **BIND9 config generation**: Go templates? Text/template with custom functions?
5. **Multi-node**: How much of the multi-node architecture to design upfront vs YAGNI?

---

## Session Log

### 2026-06-13 (Session 3)
- Integrated `sqlc` for type-safe SQL code generation
- Created `sqlc.yaml`, `pkg/db/schema.sql`, and query files in `pkg/db/queries/`
- Generated code in `pkg/db/sqlc/` — type-safe queries for users, zones, records, audit_log
- Added `pkg/db/models/convert.go` — conversion functions from sqlc types to model types (`UserFromSQLC`, `ZoneFromSQLC`, etc.)
- All services refactored to use `*sqlc.Queries` instead of manual SQL strings
- All 6 todo.md tasks now complete
- 10 packages, all tests passing, go vet clean

### 2026-06-13 (Session 2)
- Fixed broken tests from user changes (config → YAML, jsend, encryptcookie)
- Added `.JSON(c)` method to FailBuilder for API consistency
- Modular monolith: server no longer knows auth internals — `AuthMiddleware()` lives on auth service
- Moved all DB scanning to models
- Restructured: modules → `server/module/`, models → `db/models/`, middleware → `server/middleware/`

### 2026-06-12 (Session 1)
- Reviewed entire codebase state
- Created `PLAN.md` with full implementation roadmap
- Phase 0 complete: config, db, server, logging, error handling (18 tests)
- Phase 1 complete: models, auth (JWT + bcrypt + RBAC), audit (28 auth tests + 6 audit tests)
- Phase 2 complete: zones + records CRUD with 10 DNS record types
- Total: 10 packages, all tests passing, go vet clean
