# Phase 2: Domain Models & Data Layer — Execution Plan

**Generated:** 2026-03-21
**Goal:** Define repository model and SQLite database setup

## Context Summary

Phase 2 creates the data foundation. Key decisions:
- D-01: SQLite for v1 (modernc.org/sqlite, pure Go)
- D-04: repos table (id, name, owner, description, stars, forks, language, url, star_velocity, scraped_at)
- D-05: bookmarks table (id, repo_id FK, created_at)
- D-07: Interface-based repository pattern
- D-10: Simple CREATE TABLE IF NOT EXISTS migrations

---

## Implementation Steps

### Step 1: Create Repository domain model

**Files:** `internal/model/repository.go`
**Details:**
- `Repository` struct with all fields from D-04
- JSON tags for API serialization
- `BookmarkedRepo` struct for bookmark join queries
**Verification:** File compiles, struct fields match schema

---

### Step 2: Create Bookmark domain model

**Files:** `internal/model/bookmark.go`
**Details:**
- `Bookmark` struct (id, repo_id, created_at)
- JSON tags
**Verification:** File compiles

---

### Step 3: Create Repository interface

**Files:** `internal/repository/repository.go`
**Details:**
- `Repository` interface with CRUD methods:
  - `GetByID(ctx, id) (*model.Repository, error)`
  - `GetByLanguage(ctx, language, limit) ([]model.Repository, error)`
  - `GetTrending(ctx, limit) ([]model.Repository, error)`
  - `Create(ctx, repo) error`
  - `CreateBatch(ctx, repos) error`
  - `DeleteOlderThan(ctx, time) error`
- `BookmarkRepository` interface:
  - `GetAll(ctx) ([]model.BookmarkedRepo, error)`
  - `Create(ctx, repoID) error`
  - `Delete(ctx, id) error`
**Verification:** Interface compiles, methods have correct signatures

---

### Step 4: Create SQLite repository implementation

**Files:** `internal/repository/sqlite.go`
**Details:**
- `SQLiteRepository` struct with `*sql.DB`
- `NewSQLiteRepository(db *sql.DB) *SQLiteRepository`
- Implement all interface methods
- Use parameterized queries (prevent SQL injection)
**Verification:** All methods implemented, compiles

---

### Step 5: Create SQLite bookmark repository

**Files:** `internal/repository/sqlite_bookmark.go`
**Details:**
- `SQLiteBookmarkRepository` struct with `*sql.DB`
- Implement `BookmarkRepository` interface
- Join query for `GetAll` to include repo details
**Verification:** Methods implemented, compiles

---

### Step 6: Create database connection and migration

**Files:** `internal/repository/db.go`
**Details:**
- `Open(dbPath string) (*sql.DB, error)` — opens SQLite connection
- `Migrate(db *sql.DB) error` — runs CREATE TABLE IF NOT EXISTS
- Pragma settings: WAL mode, foreign keys ON
**Verification:** Function compiles

---

### Step 7: Update config for database path

**Files:** `internal/config/config.go`
**Details:**
- Add `Database.DatabasePath` field to Config struct
- Default: `./data/githubhot.db`
- Viper key: `database.path`
**Verification:** Config compiles, loads correctly

---

### Step 8: Update config.yaml

**Files:** `config.yaml`
**Details:**
- Add database section with path
**Verification:** YAML valid

---

### Step 9: Wire database in main.go

**Files:** `cmd/server/main.go`
**Details:**
- Open database connection
- Run migrations
- Pass db to router (for future handler injection)
- Close db on shutdown
**Verification:** Server starts, db file created

---

### Step 10: Add SQLite dependency

**Files:** `go.mod`
**Commands:**
```bash
go get modernc.org/sqlite
```
**Verification:** `go mod tidy` succeeds

---

## Verification Checklist

- [ ] `go build ./cmd/server` compiles
- [ ] `go vet ./...` passes
- [ ] Server starts, creates `./data/githubhot.db`
- [ ] Tables created: repos, bookmarks
- [ ] Indexes created: idx_repos_language, idx_repos_scraped
- [ ] Repository interface methods all have implementations
- [ ] LSP diagnostics clean

## Success Criteria (from ROADMAP.md)

1. ✓ Repository struct defined (name, owner, description, stars, language, url, star_velocity)
2. ✓ SQLite database schema created
3. ✓ Database connection and migration working
4. ✓ Repository CRUD operations implemented
