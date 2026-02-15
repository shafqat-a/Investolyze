# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Investolyze is an investment analysis platform for scraping, storing, and analyzing investment opportunities from various listing sites. It features a web UI, provider-based data scraping (initially Flippa.com), and a configuration screen for managing scraping providers.

## Architecture

### Data Layer
- **Structured data** (parsed listings, metrics, financials): stored in a relational database (PostgreSQL)
- **Unstructured data** (raw text, descriptions, page content): stored in a document database (MongoDB)

### Scraping System
- Provider-based architecture: each scraping source (e.g., Flippa) is implemented as a separate provider plugin
- Providers are configurable via the web UI (URLs, schedules, credentials, selectors)
- New providers can be added without modifying core scraping logic

### Web UI
- Configuration screens for managing scraping providers
- Analysis dashboards for reviewing investment opportunities

## Tech Stack
| Layer | Technology |
|-------|-----------|
| Backend API | Go + Gin |
| Frontend | Next.js (TypeScript) |
| Scraping | Go + Colly (primary), Python/JS for edge cases |
| Structured DB | PostgreSQL 16 |
| Document DB | MongoDB 7 |
| Migrations | golang-migrate |
| ORM | sqlc (type-safe SQL → Go) |
| Dev Environment | Docker Compose |
| Task Queue | Go channels + goroutines (upgrade to Redis/NATS later if needed) |

## Project Structure
- `backend/` — Go module (`github.com/shafqat-a/Investolyze/backend`)
  - `cmd/server/` — Entrypoint
  - `internal/api/` — Gin routes, handlers, middleware
  - `internal/config/` — App configuration
  - `internal/models/` — Domain models
  - `internal/store/postgres/` — sqlc-generated code + queries
  - `internal/store/mongo/` — MongoDB operations
  - `internal/scraper/` — Engine + provider interface
  - `internal/scraper/providers/flippa/` — Flippa implementation
  - `migrations/` — SQL migration files
- `frontend/` — Next.js app (app router)
  - `src/app/` — Pages (dashboard, providers, listings)
  - `src/components/` — Shared components
  - `src/lib/api.ts` — Backend API client
- `tasks/` — `todo.md` and `lessons.md` for tracking

## Key Design Decisions
- Provider pattern for scrapers: each provider implements a common interface for fetching, parsing, and storing listing data
- Dual-database approach: relational DB for queryable structured fields, document DB for flexible unstructured content
- Scraping configuration is persisted and editable through the UI, not hardcoded

## API Endpoints
- `GET/POST/PUT/DELETE /api/providers` — manage scraping provider configs
- `POST /api/providers/:id/scrape` — trigger a scrape
- `GET /api/listings` — query/filter scraped listings
- `GET /api/listings/:id` — full listing detail (joins PG + Mongo data)

## Implementation Status
Scaffolding partially complete. Directories, tasks/, .env.example, .gitignore created. Still needs: `go mod init`, Docker Compose, backend code, frontend init, Makefile. See `tasks/todo.md` and the plan file at `.claude/plans/zazzy-growing-sifakis.md` for full details.

## Working Rules

### Planning & Execution
- Enter plan mode for any non-trivial task (3+ steps or architectural decisions)
- If something goes sideways, STOP and re-plan immediately — don't keep pushing
- Write detailed specs upfront to reduce ambiguity
- Use subagents liberally to keep main context clean; one task per subagent

### Task Management
- Write plan to `tasks/todo.md` with checkable items before implementing
- Check in before starting implementation
- Mark items complete as you go with high-level summary at each step
- Add review section to `tasks/todo.md` when done

### Verification
- Never mark a task complete without proving it works (run tests, check logs, demonstrate correctness)
- Diff behavior between main and changes when relevant
- Ask: "Would a staff engineer approve this?"

### Quality Standards
- Simplicity first: make every change as simple as possible, impact minimal code
- No temporary fixes — find root causes, senior developer standards
- For non-trivial changes: pause and ask "is there a more elegant way?"
- Skip elegance checks for simple, obvious fixes — don't over-engineer

### Bug Fixing
- Fix bugs autonomously — don't ask for hand-holding
- Point at logs, errors, failing tests — then resolve them
- Fix failing CI tests without being told how

### Self-Improvement
- After any correction from the user: update `tasks/lessons.md` with the pattern
- Write rules to prevent the same mistake recurring
- Review lessons at session start
