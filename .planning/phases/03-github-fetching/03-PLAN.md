# Phase 3: GitHub Data Fetching — Execution Plan

**Generated:** 2026-03-21
**Goal:** Fetch trending repositories from GitHub

## Context Summary

Phase 3 creates the GitHub trending scraper. Key decisions:
- D-01: Colly v2 for HTML scraping (no official trending API)
- D-02: Scrape daily + weekly trending pages
- D-04: Scraper → service → SQLite via repository interfaces
- D-05: Calculate star_velocity (current - previous)
- D-06: Background refresh every 30 min

---

## Implementation Steps

### Step 1: Add Colly dependency

**Files:** `go.mod`
**Commands:**
```bash
go get github.com/gocolly/colly/v2
```
**Verification:** `go mod tidy` succeeds

---

### Step 2: Create GitHub scraper

**Files:** `internal/scraper/github.go`
**Details:**
- `GitHubScraper` struct with `*colly.Collector`
- `NewGitHubScraper() *GitHubScraper`
- `ScrapeTrending(since string) ([]model.Repository, error)` — since = "daily" | "weekly"
- Parse HTML: `article.Box-row` selector
- Extract: repo name (h1 a), description (p), stars (a[href*=stargazers]), language (span[itemprop=programmingLanguage])
**Verification:** Function compiles, returns mock data structure

---

### Step 3: Create scraper service

**Files:** `internal/service/scraper.go`
**Details:**
- `ScraperService` struct with scraper, repository, logger
- `NewScraperService(scraper, repo, logger)`
- `FetchAndStore(ctx, since) error` — scrape + calculate velocity + persist
- `RefreshAll(ctx) error` — fetch daily + weekly
**Verification:** Service compiles

---

### Step 4: Create background refresh scheduler

**Files:** `internal/service/scheduler.go`
**Details:**
- `Scheduler` struct with service, interval, logger
- `NewScheduler(service, interval, logger)`
- `Start(ctx) error` — goroutine with ticker
- `Stop()` — graceful shutdown via context
**Verification:** Scheduler compiles

---

### Step 5: Update config for scraper settings

**Files:** `internal/config/config.go`
**Details:**
- Add `Scraper` config struct:
  - `Interval` (duration, default 30m)
  - `UserAgent` (string, default githubhot/1.0)
**Verification:** Config loads correctly

---

### Step 6: Update config.yaml

**Files:** `config.yaml`
**Details:**
- Add scraper section with interval
**Verification:** YAML valid

---

### Step 7: Wire scraper in main.go

**Files:** `cmd/server/main.go`
**Details:**
- Create GitHubScraper
- Create ScraperService with repository
- Create Scheduler
- Start scheduler in background goroutine
- Graceful shutdown: stop scheduler on SIGTERM
**Verification:** Server starts, scheduler runs

---

### Step 8: Add scraper API endpoint (for manual trigger)

**Files:** `internal/handler/scraper.go`
**Details:**
- `TriggerScrape(c *gin.Context)` — POST /api/v1/scrape
- Returns scraping result (repos count, timestamp)
**Verification:** Handler compiles

---

### Step 9: Register scraper route

**Files:** `internal/router/router.go`
**Details:**
- Add POST /api/v1/scrape route
- Pass ScraperService to handler
**Verification:** Route registered

---

## Verification Checklist

- [ ] `go build ./cmd/server` compiles
- [ ] `go vet ./...` passes
- [ ] Server starts, background scraper runs
- [ ] `curl -X POST localhost:8080/api/v1/scrape` triggers manual scrape
- [ ] SQLite database populated with trending repos
- [ ] Star velocity calculated correctly
- [ ] LSP diagnostics clean

## Success Criteria (from ROADMAP.md)

1. ✓ Can fetch daily trending repos from GitHub
2. ✓ Can fetch weekly trending repos from GitHub
3. ✓ Data persisted to SQLite database
4. ✓ Star velocity calculated (stars gained this period)
