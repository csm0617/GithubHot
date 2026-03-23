# Phase 4: REST API Endpoints - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Expose trending data via REST API. This phase creates the HTTP endpoints that the React frontend (Phase 5+) will consume. Uses repository interfaces from Phase 2, populated by scraper from Phase 3.

</domain>

<decisions>
## Implementation Decisions

### Endpoints
- **D-01:** GET /api/v1/trending — returns trending repos
- **D-02:** Query params: `period` (daily|weekly), `language` (filter), `sort` (stars|velocity)
- **D-03:** GET /api/v1/repos/:owner/:name — single repo detail

### Response Format
- **D-04:** Use pkg/api.Response[T] generic wrapper
- **D-05:** Include meta: count, cached status, last updated timestamp
- **D-06:** Standard error format with code + message

### Filtering & Sorting
- **D-07:** Language filter via repository.GetByLanguage()
- **D-08:** Sort by stars or star_velocity (in-memory sort after fetch)
- **D-09:** Default: daily, sorted by star_velocity DESC

### Caching
- **D-10:** In-memory cache with TTL (5 minutes)
- **D-11:** Cache key = query params hash
- **D-12:** Return cached=true in meta when served from cache

</decisions>

<canonical_refs>
## Canonical References

- `.planning/research/ARCHITECTURE.md` — API response format, endpoint design
- Phase 2: `internal/repository/` — Repository interface methods
- Phase 3: `internal/service/` — ScraperService for last update time

</canonical_refs>
