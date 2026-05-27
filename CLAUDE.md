# Contentsy — Social Media Content Management

Personal AI-powered social media management system. Go backend (Fiber + GORM + PostgreSQL), React frontend (Vite + Tailwind + shadcn/ui). Publish posts across multiple platforms with a calendar, attachment management, and scheduling.

## Principles

1. **Think Before Coding** — Read relevant files, understand existing patterns, then act. Never guess at architecture.
2. **Simplicity First** — No abstractions beyond what exists. No new patterns unless existing ones genuinely can't handle the task.
3. **Surgical Changes** — Modify only what's needed. Don't refactor neighbors, don't "improve" working code.
4. **Goal-Driven Execution** — Every change must serve the user's stated goal. If unsure, ask.

## Tech Stack

| Layer | Stack |
|-------|-------|
| Backend | Go 1.23, Fiber v2, GORM, PostgreSQL, JWT (golang-jwt/jwt/v5) |
| Frontend | React 19, Vite 6, Tailwind 3.4, shadcn/ui, Radix UI, Axios |
| Infra | Docker Compose, PostgreSQL |

## Architecture Patterns

**Backend layering:** `handler -> usecase -> repository -> GORM/DB`. Handlers parse HTTP, usecases contain logic, repositories abstract queries.

**Dependency injection:** Constructor-based, wired manually in `main.go`. No DI framework.

**Data ownership:** All queries filter by `owner_id` (multi-user isolation). First registered user becomes admin.

**Schema migrations:** GORM AutoMigrate + manual `DB.Exec()` for ALTER TABLE / extensions. No migration versioning tool.

**Soft deletes:** Every model uses `gorm.DeletedAt`. Queries auto-exclude deleted rows.

## Project Structure

```
backend/              Go backend (module: contentsy)
  config/             Env-based config loader
  models/             GORM models (User, Post, Attachment, Publication, Platform, PlatformAccount)
  repositories/       Data access layer (interface + GORM impl)
  usecases/           Business logic (one file per use case)
  handlers/           HTTP handlers + tests
  routes/             Fiber route setup
  middleware/         JWT auth (AuthRequired, AdminRequired)
  database/           Connection + AutoMigrate
  testutil/           Test DB setup, request builders, factories
frontend/             React 19 SPA (Vite, Tailwind, shadcn/ui)
  src/pages/          CalendarPage, PostsPage, PostCreatePage, PostEditPage, SettingsPage, LoginPage
  src/components/     Layout, ProtectedRoute
  src/contexts/       AuthContext
  src/lib/api.js      Axios client with all API methods
  src/lib/utils.js    cn(), date formatters, status helpers
docs/                 PRDs (Russian)
```

## Commands

### Backend
```bash
cd backend && go run main.go                    # Dev server
cd backend && go test ./handlers/... -v -count=1  # Handler tests
cd backend && go build ./...                     # Build
```

### Frontend
```bash
cd /opt/contentsy && npm run dev      # Vite dev server
cd /opt/contentsy && npm run build    # Production build
```

## API

Base path: `/api/v1`. Auth: Bearer JWT in `Authorization` header.

Public: `/auth/register`, `/auth/login`, `/auth/setup-status`
Protected: posts, attachments, publications, platforms, platform-accounts, calendar
Admin: `/admin/*`

## Key Environment Variables (backend)

```
DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME  — PostgreSQL connection
JWT_SECRET                                      — Token signing
PORT                                            — Server port (default 8080)
```

Frontend: `VITE_API_URL` — API base URL for builds.

## Adding a New Feature

1. **Model:** Add struct in `backend/models/`, include `gorm.Model` + `DeletedAt` + `OwnerID`
2. **Repository:** Interface + GORM implementation in `backend/repositories/`
3. **Use case:** Business logic in `backend/usecases/`, inject repos via constructor
4. **Handler:** HTTP handler in `backend/handlers/`, parse request, call use case, return JSON
5. **Routes:** Register in `backend/routes/routes.go` under appropriate group
6. **Wire:** Add repo/usecase/handler construction in `backend/main.go`
7. **Migrate:** GORM AutoMigrate handles new models automatically
8. **Frontend:** API method in `src/lib/api.js`, page/component in `src/pages/`

## What NOT to Do

- Don't add a migration framework — the project uses AutoMigrate intentionally
- Don't add a DI container — manual wiring in main.go is deliberate
- Don't add middleware for things that belong in usecases
- Don't restructure the flat package layout