# Phase 3: GitHub Data Fetching - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Fetch trending repositories from GitHub and persist to SQLite. This phase creates the scraper service that Phase 4 (REST API) will consume. No HTTP endpoints yet — pure data fetching and storage.

GitHub has no official "trending" API endpoint. Must scrape `github.com/trending` HTML page using Colly.

</domain>

<decisions>
## Implementation Decisions

### Scraper
- **D-01:** Use `github.com/gocolly/colly/v2` for HTML scraping
- **D-02:** Scrape `github.com/trending` (daily) and `github.com/trending?since=weekly` (weekly)
- **D-03:** Parse repo name, owner, description, stars, forks, language from HTML

### Data Flow
- **D-04:** Scraper → Repository service → SQLite (via repository interfaces from Phase 2)
- **D-05:** Calculate star_velocity as difference between current and previous star count
- **D-06:** Background refresh every 30 minutes (configurable)

### Star Velocity
- **D-07:** On first scrape, star_velocity = 0
- **D-08:** On subsequent scrapes, star_velocity = new_stars - old_stars

### Error Handling
- **D-09:** Log scraping errors, don't crash server
- **D-10:** Return cached data if scraping fails

</decisions>

<canonical_refs>
## Canonical References

- `.planning/research/STACK.md` — Colly scraper strategy, HTML selectors
- `.planning/research/PITFALLS.md` — GitHub rate limits, scraping fragility
- Phase 2 code: `internal/repository/` — interfaces to use

</canonical_refs>

<code_context>
## Existing Code Insights

### Established Patterns
- Repository interface: `internal/repository/repository.go`
- SQLiteRepository: `internal/repository/sqlite.go` (CreateBatch, Upsert)
- Config: `internal/config/config.go`

### Integration Points
- `internal/repository/` — use Repository.CreateBatch() for bulk insert
- `internal/config/` — add scraper interval config
- `internal/service/` — new service layer for scraper logic

</code_context>
