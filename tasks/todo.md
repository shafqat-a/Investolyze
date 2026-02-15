# Investolyze — TODO

## Phase 1: Foundation
- [x] Project scaffolding (directories, go.mod, package.json)
- [x] Docker Compose setup (PG, Mongo, backend, frontend)
- [x] Backend foundation (Gin server, config, DB connections, migrations, Makefile)

## Phase 2: Core
- [x] Provider interface and scrape engine
- [x] Flippa provider implementation (JSON extraction from embedded STATE variable, replaced Colly CSS selectors)
- [x] API layer (providers CRUD, scrape trigger, listings) — sqlc + full handlers

## Phase 3: Frontend
- [x] Next.js app with app router (TypeScript, Tailwind, standalone output)
- [x] API client, types, and format helpers (src/lib/)
- [x] Shared components (Nav, StatusBadge, Pagination)
- [x] Provider pages (list with edit/delete/scrape, create form, edit form)
- [x] Listings pages (paginated table, detail view with collapsible raw JSON)
- [x] Dashboard (provider count, listing count, quick links)
- [x] Docker integration (multi-stage Dockerfile, .dockerignore, compose build args)
