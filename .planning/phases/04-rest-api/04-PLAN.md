# Phase 4: REST API Endpoints — Execution Plan

**Generated:** 2026-03-21
**Goal:** Expose trending data via REST API

## Context Summary

Phase 4 creates the REST API for frontend consumption. Key decisions:
- D-01: GET /api/v1/trending with period, language, sort params
- D-03: GET /api/v1/repos/:owner/:name for repo detail
- D-04: Use Response[T] wrapper from pkg/api
- D-10: In-memory cache with 5min TTL

---

## Implementation Steps

### Step 1: Create trending handler

**Files:** `internal/handler/trending.go`
**Details:**
- `TrendingHandler` struct with repository + cache
- `GetTrending(c *gin.Context)` — parse query params, fetch, sort, respond
- Query params: `period` (default daily), `language` (optional), `sort` (default velocity)
- Use Response[[]model.Repository] wrapper
**Verification:** Handler compiles

---

### Step 2: Create repo detail handler

**Files:** `internal/handler/repo.go`
**Details:**
- `GetRepo(c *gin.Context)` — parse owner/name from path
- Use repository.GetByID()
- Return Response[model.Repository]
**Verification:** Handler compiles

---

### Step 3: Create in-memory cache

**Files:** `internal/cache/cache.go`
**Details:**
- `Cache` struct with sync.RWMutex + map
- `Get(key) (value, bool)`
- `Set(key, value, ttl)`
- Background cleanup goroutine
**Verification:** Cache compiles

---

### Step 4: Update router with new endpoints

**Files:** `internal/router/router.go`
**Details:**
- Register GET /api/v1/trending
- Register GET /api/v1/repos/:owner/:name
- Pass repository + cache to handlers
**Verification:** Routes registered

---

### Step 5: Wire in main.go

**Files:** `cmd/server/main.go`
**Details:**
- Create cache instance
- Create handlers with repository + cache
- Pass to router
**Verification:** Server starts, endpoints work

---

## Verification Checklist

- [ ] `go build ./cmd/server` compiles
- [ ] GET /api/v1/trending returns repos
- [ ] GET /api/v1/trending?period=weekly works
- [ ] GET /api/v1/trending?language=Go filters
- [ ] GET /api/v1/trending?sort=stars works
- [ ] GET /api/v1/repos/:owner/:name returns single repo
- [ ] Response includes meta (count, cached, updated)
- [ ] LSP diagnostics clean

## Success Criteria (from ROADMAP.md)

1. ✓ GET /api/trending?period=daily|weekly returns repo list
2. ✓ GET /api/trending supports language filter parameter
3. ✓ GET /api/trending supports sort=stars parameter
4. ✓ Response includes metadata (cached status, update time)
