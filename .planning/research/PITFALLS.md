# Common Pitfalls: GitHub Trending Dashboard & Data Aggregation Tools

This document catalogs common pitfalls encountered when building GitHub trending dashboards, ranked repositories, and data aggregation tools. Use this as a pre-mortem checklist during design and a reference during implementation.

---

## Table of Contents

1. [Data Fetching Pitfalls](#1-data-fetching-pitfalls)
   - [GitHub API Rate Limits](#11-github-api-rate-limits)
   - [GitHub API Authentication](#12-github-api-authentication)
   - [Data Freshness & Staleness](#13-data-freshness--staleness)
   - [Web Scraping Fragility](#14-web-scraping-fragility)
2. [Performance Pitfalls](#2-performance-pitfalls)
   - [Caching Strategy Failures](#21-caching-strategy-failures)
   - [Large List Rendering](#22-large-list-rendering)
   - [Cache Stampedes](#23-cache-stampedes)
3. [Security Pitfalls](#3-security-pitfalls)
   - [API Key Exposure](#31-api-key-exposure)
   - [Input Validation](#32-input-validation)
   - [Proxy/VPN Pitfalls](#33-proxyvpn-pitfalls)
4. [Scaling Pitfalls](#4-scaling-pitfalls)
   - [Database Bottlenecks](#41-database-bottlenecks)
   - [Concurrent User Load](#42-concurrent-user-load)
   - [Background Job Failures](#43-background-job-failures)

---

## 1. Data Fetching Pitfalls

### 1.1 GitHub API Rate Limits

GitHub enforces **two distinct rate limit systems** that catch teams off guard.

| Limit Type | Trigger | Limit | Consequence |
|------------|---------|-------|-------------|
| **Primary** | Per hour, per auth method | 60/hr (unauth), 5,000/hr (PAT), 15,000/hr (GitHub App on Enterprise org) | `403` with `x-ratelimit-remaining: 0` |
| **Secondary** | Per minute, behavioral | 100 concurrent, 900 points/min | `403` with "secondary rate limit" message; potential **account ban** |

#### Warning Signs
- Response headers show `x-ratelimit-remaining: 0`
- Receiving `"You have exceeded a secondary rate limit"` error messages
- IP or token suddenly blocked without warning
- `429 Too Many Requests` responses

#### Prevention Strategy

```go
// Go: Use go-github-ratelimit library as an http.RoundTripper wrapper
import (
    github_ratelimit "github.com/gofri/go-github-ratelimit/v2"
)

rateLimiter, err := github_ratelimit.NewClient(nil)
if err != nil {
    log.Fatal(err)
}
client := github.NewClient(rateLimiter).WithAuthToken(os.Getenv("GITHUB_PAT"))

// Key practices:
// 1. Always authenticate — unauthenticated limits are 60/hr vs 5000/hr
// 2. Implement exponential backoff for secondary limits
// 3. Use conditional requests (ETag/If-None-Match) to avoid re-fetching unchanged data
// 4. Monitor rate limit headers on every response
// 5. For production: use GitHub App (installation tokens scale with org size)
```

**Severity: Critical** — Hitting rate limits during peak usage will cause dashboard downtime. Secondary limit abuse can result in permanent API access loss.

---

### 1.2 GitHub API Authentication

#### Warning Signs
- Using long-lived personal access tokens (PATs) in production
- Token committed to version control history
- No token rotation strategy
- GitHub App permissions too broad

#### Prevention Strategy

| Approach | Rate Limit | Best For |
|----------|------------|----------|
| Unauthenticated | 60/hr | Read-only public data demos |
| Personal Access Token | 5,000/hr | Single developer tools |
| GitHub App (installation token) | 5,000–15,000/hr + scales | Production applications |

```go
// Use GitHub App for production (scales with organization size)
import "github.com/bradleyfalzon/ghinstallation/v2"

itr, err := ghinstallation.NewKeyFromFile(
    http.DefaultTransport,
    appID,           // GitHub App ID
    installationID,  // Installation ID
    "private-key.pem",
)
client := github.NewClient(
    ghinstallation.NewClient(itr, nil),
)
```

- Store private keys in **environment variables or secrets manager** (AWS Secrets Manager, HashiCorp Vault)
- Implement token rotation for PATs
- Use **fine-grained PATs** (resource-specific permissions) over classic PATs

**Severity: Critical** — Leaked tokens can be harvested by automated bots within minutes of exposure. 39 million secrets leaked on GitHub in 2024 alone.

---

### 1.3 Data Freshness & Staleness

#### Warning Signs
- Users seeing "hot" repos from 24+ hours ago
- No cache invalidation strategy
- Trending data changes but dashboard doesn't update
- Inconsistent data between refreshes

#### Prevention Strategy

GitHub trending data naturally has a **12-24 hour lag** inherent to how GitHub calculates trending. Set user expectations accordingly.

```go
// Cache with appropriate TTL
type TrendingCache struct {
    redis *redis.Client
}

func (c *TrendingCache) Get(ctx context.Context, language string) ([]byte, error) {
    key := fmt.Sprintf("trending:%s", language)
    
    // Cache for 30 minutes — GitHub trending refreshes ~hourly
    // But trending calculations themselves have lag
    cached, err := c.redis.Get(ctx, key).Bytes()
    if err == nil {
        return cached, nil
    }
    
    // Fetch from GitHub API, calculate trends, cache result
    data := calculateTrending()
    
    // Set TTL with some randomness to prevent thundering herd
    jitter := time.Duration(rand.Intn(300)) * time.Second
    c.redis.Set(ctx, key, data, 30*time.Minute+jitter)
    
    return data, nil
}
```

**Severity: High** — Stale trending data defeats the dashboard's purpose. Users expect near-real-time trends.

---

### 1.4 Web Scraping Fragility

GitHub's trending page is **NOT behind Cloudflare**, but scraping it is still fragile for structural reasons.

#### Warning Signs
- HTML structure changes break parsers silently (common after GitHub redesigns)
- CSS class names used in selectors (classes are not stable API)
- No error handling for missing elements
- Bot-like request patterns detected

#### Prevention Strategy

| Scraping Method | Reliability | Maintenance Burden |
|----------------|-------------|-------------------|
| **GitHub API (recommended)** | High | Low |
| GitHub GraphQL API | High (complex queries) | Medium |
| Scrape trending page HTML | Low (breaks on redesigns) | High |

If scraping is unavoidable:

```go
// Use API where possible; scrape is fallback only
// Parser should be resilient to missing fields
type Repo struct {
    Name        string // Required
    Description string // May be empty
    Stars       int    // Required
    Language    string // May be empty/missing
    // Don't rely on specific CSS classes
}

func parseRepoFromHTML(html string) (*Repo, error) {
    // Use robust selectors that survive redesigns
    // Check for nil/missing elements
    // Log parsing failures for debugging
}
```

**Anti-bot measures GitHub uses:**
- IP-based rate limiting
- Request fingerprinting
- Behavioral analysis (mouse movements, timing)
- CAPTCHAs for suspicious patterns

**Severity: High** — Scraping can break without warning, causing gaps in data collection. API is the reliable path.

---

## 2. Performance Pitfalls

### 2.1 Caching Strategy Failures

#### Warning Signs
- Every user request triggers a GitHub API call
- Redis/memory cache growing unbounded
- Cache hit rate below 80%
- Stale data served for hours

#### Prevention Strategy

Implement a **multi-tier caching** approach:

```
Request → Redis (distributed cache) → Go In-Memory (LRU) → GitHub API
```

```go
// Two-tier cache: Redis (distributed) + In-Memory (fast local access)
import (
    "github.com/redis/go-redis/v9"
    "github.com/dgraph-io/ristretto"
)

// Ristretto for in-memory cache (< 1ms access)
localCache, _ := ristretto.NewCache(&ristretto.Config{
    NumCounters: 1e7,
    MaxCost: 1 << 30, // 1GB
    BufferItems: 64,
})

// Redis for distributed cache (shared across instances)
redisClient := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    PoolSize: 100,
})

// Cache-aside pattern
func GetTrending(ctx context.Context, language string) ([]byte, error) {
    cacheKey := fmt.Sprintf("trending:v2:%s", language)
    
    // 1. Check local cache first (< 1ms)
    if val, ok := localCache.Get(cacheKey); ok {
        return val.([]byte), nil
    }
    
    // 2. Check Redis (< 5ms)
    if val, err := redisClient.Get(ctx, cacheKey).Bytes(); err == nil {
        localCache.Set(cacheKey, val, 1) // Populate local cache
        return val, nil
    }
    
    // 3. Fetch from source
    data := fetchFromGitHubAPI(language)
    
    // 4. Store in both layers
    redisClient.Set(ctx, cacheKey, data, 30*time.Minute)
    localCache.Set(cacheKey, data, 1)
    
    return data, nil
}
```

**Cache TTL recommendations:**
| Data Type | TTL | Reasoning |
|-----------|-----|-----------|
| Trending repos | 30 min | GitHub recalculates ~hourly |
| Repository details | 1 hour | Rarely changes |
| User profiles | 24 hours | Slowly changing |
| Star counts | 15 min | Volatile but not real-time critical |

**Severity: High** — Without caching, you'll hit rate limits immediately under any real traffic. Cache is mandatory infrastructure.

---

### 2.2 Large List Rendering

#### Warning Signs
- React app freezes when scrolling through 100+ repos
- High memory usage (>500MB for dashboard)
- Slow initial page load (>3 seconds)
- Main thread blocking during data processing

#### Prevention Strategy

**Use list virtualization** — only render visible rows:

```tsx
// React + TanStack Virtual for smooth scrolling
import { useVirtualizer } from '@tanstack/react-virtual';

function TrendingList({ repos }: { repos: Repo[] }) {
  const parentRef = useRef<HTMLDivElement>(null);
  
  const virtualizer = useVirtualizer({
    count: repos.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 72, // Fixed row height
    overscan: 10, // Render 10 extra rows above/below viewport
  });

  return (
    <div ref={parentRef} style={{ height: '600px', overflow: 'auto' }}>
      <div style={{ height: virtualizer.getTotalSize() }}>
        {virtualizer.getVirtualItems().map((virtualRow) => (
          <div
            key={virtualRow.key}
            style={{
              position: 'absolute',
              top: virtualRow.start,
              height: virtualRow.size,
            }}
          >
            <RepoCard repo={repos[virtualRow.index]} />
          </div>
        ))}
      </div>
    </div>
  );
}
```

**Performance thresholds:**

| Data Size | Recommended Approach |
|-----------|---------------------|
| < 100 items | Standard `.map()` |
| 100–1,000 | `React.memo` on rows |
| 1,000+ | **List virtualization mandatory** |
| Infinite feed | Virtualization + infinite scroll |

**Additional optimizations:**
- `React.memo()` on row components to prevent re-renders
- Stable `key` props (use `repo.id`, not index)
- Debounce search/filter inputs (150-300ms)
- Move expensive filtering to Web Workers for >10K items

**Severity: High** — Poor performance causes users to abandon the dashboard. Mobile users are especially affected.

---

### 2.3 Cache Stampedes

#### Warning Signs
- Multiple goroutines simultaneously fetching same data after cache miss
- Redis CPU spikes during cache expiry
- Inconsistent data served during concurrent fetches

#### Prevention Strategy

```go
// Prevent stampedes with singleflight pattern
import "golang.org/x/sync/singleflight"

var group singleflight.Group

func GetTrending(ctx context.Context, language string) ([]byte, error) {
    cacheKey := fmt.Sprintf("trending:%s", language)
    
    // Check cache first
    if cached, err := redisClient.Get(ctx, cacheKey).Bytes(); err == nil {
        return cached, nil
    }
    
    // singleflight ensures only ONE goroutine fetches per key
    // Other goroutines wait and receive the same result
    result, err, _ := group.Do(cacheKey, func() (interface{}, error) {
        // Double-check cache (another goroutine may have populated it)
        if cached, err := redisClient.Get(ctx, cacheKey).Bytes(); err == nil {
            return cached, nil
        }
        
        data := fetchFromGitHubAPI(language)
        redisClient.Set(ctx, cacheKey, data, 30*time.Minute)
        return data, nil
    })
    
    return result.([]byte), err
}
```

**Severity: Medium** — Cache stampedes cause unnecessary API calls and Redis load. Not critical but wastes resources.

---

## 3. Security Pitfalls

### 3.1 API Key Exposure

#### Warning Signs
- GitHub PAT in environment variables accessed by frontend code
- API tokens logged in server responses
- Token visible in browser Network tab
- No secrets rotation policy

#### Prevention Strategy

**Critical rules:**
1. **Never expose GitHub tokens to the frontend** — all API calls go through your Go backend
2. Store secrets in environment variables, not in code or config files
3. Use `.env.example` as a template (without real values) and add `.env` to `.gitignore`
4. Rotate tokens regularly (every 6 months minimum)

```bash
# .gitignore
.env
.env.local
.env.production

# .env.example (safe to commit)
GITHUB_TOKEN=your_token_here
REDIS_URL=redis://localhost:6379
```

```go
// Backend: Load from environment, never expose to frontend
func init() {
    githubToken = os.Getenv("GITHUB_TOKEN")
    if githubToken == "" {
        log.Fatal("GITHUB_TOKEN environment variable required")
    }
}

// API response: Strip sensitive fields
type APIResponse struct {
    Data    interface{} `json:"data"`
    Fetched time.Time   `json:"fetched"`
    // NEVER include: githubToken, internalError details
}
```

**For production:**
- Use secrets manager (AWS Secrets Manager, HashiCorp Vault, Azure Key Vault)
- GitHub App private keys should be fetched from secrets manager at startup
- Consider OIDC federation to avoid long-lived credentials

**Severity: Critical** — Exposed tokens are harvested by automated bots within minutes. 39M secrets leaked on GitHub in 2024. Leaked tokens provide full API access to attackers.

---

### 3.2 Input Validation

#### Warning Signs
- No validation on `language` filter parameter
- SQL injection possible through query parameters
- XSS possible in repo descriptions (GitHub content)
- No sanitization before rendering

#### Prevention Strategy

```go
// Validate and sanitize all user inputs
var validLanguages = map[string]bool{
    "go": true, "python": true, "javascript": true, "typescript": true,
    "rust": true, "java": true, "kotlin": true, "swift": true,
    // ... all GitHub-supported languages
}

func getLanguage(r *http.Request) (string, error) {
    lang := r.URL.Query().Get("language")
    
    // Normalize to lowercase
    lang = strings.ToLower(strings.TrimSpace(lang))
    
    // Default to "all" if empty
    if lang == "" {
        return "all", nil
    }
    
    // Whitelist validation
    if !validLanguages[lang] {
        return "", fmt.Errorf("invalid language: %s", lang)
    }
    
    return lang, nil
}
```

```tsx
// React: Sanitize content from GitHub (XSS prevention)
import DOMPurify from 'dompurify';

function RepoDescription({ description }: { description: string }) {
    // GitHub descriptions are user-controlled — sanitize before rendering
    const sanitized = DOMPurify.sanitize(description || '');
    return <p dangerouslySetInnerHTML={{ __html: sanitized }} />;
}
```

**Severity: High** — Malicious inputs can cause security breaches or deface your dashboard.

---

### 3.3 Proxy/VPN Pitfalls

#### Warning Signs
- IP blocked after concentrated scraping
- Using datacenter IPs that are easily identified
- No proxy rotation strategy
- TLS fingerprints rejected by WAFs

#### Prevention Strategy

If using proxies for scraping (not recommended for GitHub API approach):

| Proxy Type | Detection Rate | Cost | Best For |
|------------|---------------|------|----------|
| Datacenter | High | Low | Testing only |
| Residential | Low | High | Production scraping |
| Mobile | Very Low | Very High | Critical operations |

**However:** If you're using the GitHub API properly, proxies are **unnecessary**. The API is designed to handle legitimate use cases without circumvention.

**Severity: Medium** — Unnecessary complexity and potential ToS violations if used to circumvent rate limits.

---

## 4. Scaling Pitfalls

### 4.1 Database Bottlenecks

#### Warning Signs
- Database CPU at 80%+ during peak hours
- Query times > 100ms for simple lookups
- Connection pool exhaustion
- Slow dashboard loads despite caching

#### Prevention Strategy

```go
// Optimize database queries
type RepoStore struct {
    db *sql.DB
}

// Use proper indexes
func init() {
    // Indexes for common query patterns
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_repos_stars ON repos(stars DESC)`)
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_repos_language ON repos(language)`)
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_repos_fetched ON repos(fetched_at)`)
}

// Batch inserts instead of individual inserts
func (s *RepoStore) InsertBatch(repos []Repo) error {
    // Use batch insert with parameterized queries
    query := `INSERT INTO repos (name, stars, language, fetched_at) VALUES `
    values := make([]string, 0, len(repos))
    args := make([]interface{}, 0, len(repos)*4)
    
    for i, r := range repos {
        values = append(values, fmt.Sprintf("($%d,$%d,$%d,$%d)", 
            i*4+1, i*4+2, i*4+3, i*4+4))
        args = append(args, r.Name, r.Stars, r.Language, r.FetchedAt)
    }
    
    query += strings.Join(values, ",")
    query += " ON CONFLICT(name) DO UPDATE SET stars = EXCLUDED.stars"
    
    _, err := s.db.Exec(query, args...)
    return err
}

// Connection pool settings
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

**Severity: High** — Database bottlenecks cascade into application unavailability. Plan capacity before launch.

---

### 4.2 Concurrent User Load

#### Warning Signs
- Response times spike during peak hours
- Backend instances at 100% CPU
- Inconsistent trending data between requests
- Cache serving stale data during traffic spikes

#### Prevention Strategy

```go
// Horizontal scaling with stateless backend
// All state in Redis (sessions, cache)
// Go backend is stateless and can scale horizontally

// Rate limit your own API for users
import "github.comul不出来/golang-limiter"

func RateLimitMiddleware() gin.HandlerFunc {
    limiter := golang_limiter.New(100, 200) // 100 req/sec, burst 200
    
    return func(c *gin.Context) {
        if !limiter.Allow(c.ClientIP()) {
            c.AbortWithStatusJSON(429, gin.H{
                "error": "Too many requests. Please slow down.",
            })
            return
        }
        c.Next()
    }
}
```

**Multi-instance architecture:**
```
                    ┌─────────────┐
                    │   Load Balancer   │
                    └───────┬─────────┘
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
   ┌────▼────┐        ┌────▼────┐        ┌────▼────┐
   │  Go API  │        │  Go API  │        │  Go API  │
   │ Instance │        │ Instance │        │ Instance │
   └────┬────┘        └────┬────┘        └────┬────┘
        │                   │                   │
        └───────────────────┼───────────────────┘
                            │
                    ┌───────▼───────┐
                    │     Redis      │
                    │  (Shared Cache) │
                    └───────────────┘
```

**Severity: High** — Users expect instant responses. Slowdowns cause abandonment.

---

### 4.3 Background Job Failures

#### Warning Signs
- Dashboard shows stale data with no refresh
- No alerts when background job fails
- Jobs not retrying after transient failures
- Data gaps during deployments

#### Prevention Strategy

```go
// Robust background job with retries and monitoring
import (
    "github.com/robfig/cron/v3"
    "github.com/sirupsen/logrus"
)

type TrendingFetcher struct {
    github *github.Client
    store  *RepoStore
    redis  *redis.Client
    logger *logrus.Logger
}

func (f *TrendingFetcher) FetchJob() {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
    defer cancel()
    
    for _, language := range validLanguages {
        if err := f.fetchAndCache(ctx, language); err != nil {
            f.logger.WithFields(logrus.Fields{
                "language": language,
                "error":    err.Error(),
            }).Error("Failed to fetch trending")
            
            // Exponential backoff retry
            f.retryWithBackoff(ctx, language, 3)
        }
    }
}

func (f *TrendingFetcher) retryWithBackoff(ctx context.Context, lang string, maxRetries int) {
    for i := 0; i < maxRetries; i++ {
        select {
        case <-ctx.Done():
            return
        case <-time.After(time.Duration(math.Pow(2, float64(i))) * time.Second):
            if err := f.fetchAndCache(ctx, lang); err == nil {
                return
            }
        }
    }
    // After all retries fail: alert on-call
    f.alertOnFailure(lang)
}

func main() {
    cronScheduler := cron.New()
    // Run every 30 minutes
    cronScheduler.AddFunc("*/30 * * * *", fetcher.FetchJob)
    cronScheduler.Start()
}
```

**Monitoring essentials:**
- Track job success/failure rates
- Alert on consecutive failures
- Log execution times for capacity planning
- Monitor cache freshness (max age of cached data)

**Severity: Medium** — Background job failures cause data staleness. Not immediately user-visible but degrades dashboard value over time.

---

## Quick Reference: Pitfall Severity Matrix

| Pitfall | Severity | Detection Time | Fix Complexity |
|---------|----------|----------------|----------------|
| GitHub API rate limits | Critical | Immediate | Medium |
| API key exposure | Critical | Minutes (if leaked) | Low |
| No caching strategy | High | Immediate | Low |
| Large list rendering | High | Under load | Medium |
| Web scraping fragility | High | Unpredictable | High |
| Database bottlenecks | High | Under load | Medium |
| Concurrent user load | High | Under load | Medium |
| Data freshness | Medium | Gradual | Low |
| Cache stampedes | Medium | Under load | Low |
| Background job failures | Medium | Delayed | Medium |
| Input validation | High | Security audit | Low |
| Proxy/VPN issues | Medium | When blocked | High |

---

## Additional Resources

- [GitHub REST API Best Practices](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api)
- [GitHub Rate Limiting Documentation](https://docs.github.com/en/rest/overview/rate-limits-for-the-rest-api)
- [go-github-ratelimit library](https://github.com/gofri/go-github-ratelimit)
- [TanStack Virtual (React virtualization)](https://tanstack.com/virtual)
- [Redis Production Best Practices](https://redis.io/docs/latest/develop/clients/go/produsage/)
- [OWASP API Security Top 10](https://owasp.org/API-Security/)
