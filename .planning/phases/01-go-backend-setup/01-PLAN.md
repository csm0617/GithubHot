# Phase 1: Go Backend Setup — Execution Plan

**Generated:** 2026-03-21
**Goal:** Initialize Go project with clean architecture structure

## Context Summary

Phase 1 scaffolds the Go backend foundation for GithubHot. Key decisions from context:
- **D-01:** Gin v1.9+ as HTTP framework
- **D-02:** Clean Architecture layout (cmd/, internal/, pkg/)
- **D-03:** YAML config + env vars (using viper)
- **D-04:** uber-go/zap for structured logging
- **D-05:** CORS + zap logger + recovery middleware
- **D-06:** GET /health endpoint returning `{"status": "ok"}`

No business logic — pure scaffolding.

---

## Implementation Steps

### Step 1: Initialize Go module and directory structure

**Files:** `go.mod`, directory skeleton
**Commands:**
```bash
mkdir -p cmd/server
mkdir -p internal/{handler,service,repository,model,middleware,router}
mkdir -p pkg/api
```
**Verification:** `ls -la` shows correct directory tree

---

### Step 2: Create main.go entry point

**Files:** `cmd/server/main.go`
**Details:**
- Load config (viper)
- Initialize zap logger
- Create Gin engine
- Register middleware (CORS, logger, recovery)
- Register routes via router package
- Start server on `:8080` (configurable)
**Verification:** `go build ./cmd/server` compiles without errors

---

### Step 3: Create config package

**Files:** `internal/config/config.go`
**Details:**
- Define `Config` struct with ServerPort, LogLevel, CORS settings
- Use viper to load from `config.yaml` + env var overrides
- Export `Load() (*Config, error)` function
**Verification:** Unit test or manual check that defaults load

---

### Step 4: Create logger package

**Files:** `internal/middleware/logger.go`
**Details:**
- Initialize zap production logger
- Create Gin middleware that logs request method, path, status, latency
- Export `LoggerMiddleware() gin.HandlerFunc`
**Verification:** Middleware compiles, imports correct

---

### Step 5: Create CORS middleware

**Files:** `internal/middleware/cors.go`
**Details:**
- Use `github.com/gin-contrib/cors` or manual implementation
- Allow frontend dev origin (`http://localhost:5173`)
- Allow standard HTTP methods
- Export `CORSMiddleware() gin.HandlerFunc`
**Verification:** Middleware compiles

---

### Step 6: Create recovery middleware

**Files:** `internal/middleware/recovery.go`
**Details:**
- Wrap Gin's built-in recovery with stack trace logging
- Log panic via zap
- Export `RecoveryMiddleware() gin.HandlerFunc`
**Verification:** Middleware compiles

---

### Step 7: Create router package

**Files:** `internal/router/router.go`
**Details:**
- `Setup(cfg *config.Config, logger *zap.Logger) *gin.Engine`
- Register middleware
- Register `/health` route → handler.HealthCheck
- Add placeholder route group `/api/v1` for future phases
**Verification:** Router setup function signature correct

---

### Step 8: Create health handler

**Files:** `internal/handler/health.go`
**Details:**
- `HealthCheck(c *gin.Context)` → returns `{"status": "ok"}` with 200
**Verification:** Handler compiles

---

### Step 9: Create API response helpers

**Files:** `pkg/api/response.go`
**Details:**
- `Response[T]` generic struct with `Data` and `Meta`
- `Success(c *gin.Context, data interface{})` helper
- `Error(c *gin.Context, code int, message string)` helper
**Verification:** Package compiles

---

### Step 10: Create config.yaml with defaults

**Files:** `config.yaml` (project root)
**Details:**
```yaml
server:
  port: 8080
  log_level: info
cors:
  allowed_origins:
    - http://localhost:5173
```
**Verification:** File exists, valid YAML

---

### Step 11: Initialize go.mod and install dependencies

**Files:** `go.mod`, `go.sum`
**Commands:**
```bash
go mod init github.com/youruser/githubhot
go get github.com/gin-gonic/gin
go get github.com/gin-contrib/cors
go get go.uber.org/zap
go get github.com/spf13/viper
```
**Verification:** `go mod tidy` succeeds

---

### Step 12: Wire everything in main.go and test

**Files:** `cmd/server/main.go`
**Details:**
- Final wiring: config → logger → router → server start
- Run `go run ./cmd/server`
- Hit `GET http://localhost:8080/health`
**Verification:** Returns `{"status": "ok"}` with 200

---

## Verification Checklist

- [ ] `go build ./cmd/server` compiles without errors
- [ ] `go vet ./...` passes
- [ ] `go run ./cmd/server` starts on port 8080
- [ ] `curl localhost:8080/health` returns `{"status":"ok"}`
- [ ] CORS headers present in response
- [ ] Request logs appear in terminal (zap structured JSON)
- [ ] Directory structure matches D-02 layout
- [ ] Config loads from `config.yaml` with env var override support

---

## Risk Notes

1. **viper vs envconfig**: Context says "use viper or envconfig". Using viper for YAML + env support.
2. **Gin CORS middleware**: `gin-contrib/cors` is the standard approach — if unavailable, manual implementation needed.
3. **Go version**: Assume Go 1.21+ for generics support (needed for pkg/api Response[T]).
4. **No tests yet**: Phase 1 is scaffolding — unit tests in later phases.

---

## Success Criteria (from ROADMAP.md)

1. Go module initialized with proper structure (cmd/, internal/, pkg/) ✓
2. Gin framework configured with middleware (CORS, logging, recovery) ✓
3. Router skeleton ready for endpoints ✓
4. Basic health check endpoint working ✓
