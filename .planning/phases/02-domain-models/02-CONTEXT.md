# Phase 2: Domain Models & Data Layer - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Define repository model and SQLite database setup. This phase creates the data layer that Phase 3 (GitHub Data Fetching) will populate and Phase 4 (REST API) will serve. No HTTP handlers yet — pure domain and persistence logic.

</domain>

<decisions>
## Implementation Decisions

### Database
- **D-01:** SQLite for v1 (file-based, zero setup)
- **D-02:** Use `modernc.org/sqlite` (pure Go, no CGO required)
- **D-03:** Database file at `./data/githubhot.db`

### Schema
- **D-04:** repos table with: id (TEXT PK), name, owner, description, stars, forks, language, url, star_velocity, scraped_at
- **D-05:** bookmarks table with: id (INTEGER PK AUTO), repo_id (FK), created_at
- **D-06:** Indexes on language and scraped_at for filtering

### Repository Pattern
- **D-07:** Interface-based repository pattern in `internal/repository/`
- **D-08:** SQLiteRepository implements Repository interface
- **D-09:** Interface enables future PostgreSQL migration without changing service layer

### Migrations
- **D-10:** Simple migration on startup (CREATE TABLE IF NOT EXISTS)
- No migration tooling needed for v1 schema

</decisions>

<canonical_refs>
## Canonical References

- `.planning/research/STACK.md` — SQLite schema design, driver recommendations
- `.planning/REQUIREMENTS.md` — TREND-03 requirement
- Phase 1 code: `internal/` structure, existing patterns

</canonical_refs>

<code_context>
## Existing Code Insights

### Established Patterns
- Clean Architecture: handler → service → repository
- Config via viper (internal/config)
- Structured logging via zap

### Integration Points
- `internal/config/` — will add DB path config
- `internal/model/` — domain models go here
- `internal/repository/` — data access layer

</code_context>
