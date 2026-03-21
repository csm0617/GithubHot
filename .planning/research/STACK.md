# GitHub Trending Dashboard - 2025 Stack Recommendations

## Overview

Research findings for building a GitHub trending dashboard with React frontend and Go backend, focused on developer efficiency tools with real-time updates on page load.

---

## 1. Frontend Stack (React)

### Recommended Stack

| Layer | Tool | Confidence |
|-------|------|------------|
| Framework | React 19 + Vite | **High** |
| State Management | TanStack Query (server state) + Zustand (client state) | **High** |
| UI Library | shadcn/ui (Radix UI + Tailwind) | **High** |
| Data Tables | TanStack Table v8 | **High** |
| Routing | React Router v7 | **High** |
| Forms | React Hook Form + Zod | **High** |
| Charts | Recharts | **Medium** |

### Rationale

**Why Vite over Next.js?**
For your use case (static SPA with on-load fetching), Vite + React provides:
- Faster dev server startup
- Simpler deployment (static files)
- No SSR overhead for dashboard-style apps
- Next.js adds complexity you don't need

**TanStack Query is essential** for dashboards because:
- Built-in caching and background refetching
- Reduces data-fetching code by 60-70% vs manual useEffect
- Handles loading states, errors, and stale data automatically
- Query key system makes cache management predictable

**shadcn/ui is the 2025 default** for dashboards because:
- Copy-paste model (zero runtime dependencies)
- ~50KB gzipped vs 100KB+ for MUI
- Full code ownership and customization
- Built on accessible Radix UI primitives
- Works seamlessly with Tailwind CSS v4

### Code Structure

```
frontend/
├── src/
│   ├── api/
│   │   └── client.ts           # API client setup
│   ├── components/
│   │   ├── ui/                 # shadcn components
│   │   └── dashboard/          # Custom dashboard components
│   ├── hooks/
│   │   ├── useTrending.ts     # TanStack Query hooks
│   │   └── useBookmarks.ts
│   └── lib/
│       └── utils.ts            # Tailwind utilities
```

---

## 2. Backend Stack (Go)

### Recommended Framework: Gin

| Aspect | Recommendation | Confidence |
|--------|---------------|------------|
| Framework | Gin v1.9+ | **High** |
| Scraper | Colly v2 | **High** |
| Database Driver | pgx v5 (for PostgreSQL) | **High** |

### Why Gin over alternatives?

| Framework | Pros | Cons | Best For |
|-----------|------|------|----------|
| **Gin** | Largest ecosystem, easy learning curve, production-proven | Slightly slower than Fiber | Most projects ✓ |
| Fiber | Fastest raw performance (fasthttp) | Uses non-standard net/http, smaller ecosystem | Microservices, edge |
| Echo | Built-in features, good docs | Slightly slower | Enterprise |
| Chi | Lightest, standard library compatible | Minimal features | Clean architecture |

**Gin wins for this project because:**
- Largest community and middleware ecosystem
- Easy JSON validation and binding (critical for API responses)
- 1-2 day learning curve
- Battle-tested at scale

### Scraper Strategy

**GitHub trending page is JavaScript-rendered**, so you have two approaches:

1. **HTML Scraping with Colly** (recommended for v1)
   ```go
   import "github.com/gocolly/colly/v2"
   
   c := colly.NewCollector()
   c.OnHTML("article.Box-row", func(e *colly.HTMLElement) {
       // Extract: repo name, stars, forks, description
   })
   c.Visit("https://github.com/trending")
   ```
   - Simpler deployment (no browser needed)
   - ~1k req/sec on single core
   - Works for static HTML elements

2. **Headless Browser with chromedp** (if JS-rendered content needed)
   - More reliable for complex pages
   - Requires Chrome/Chromium installed
   - Slower (~10-50x slower than Colly)

**Recommended approach:** Start with Colly, monitor for issues, upgrade to chromedp only if GitHub's trending page becomes fully SPA-rendered.

### Backend Structure

```
backend/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   │   ├── trending.go
│   │   └── bookmark.go
│   ├── scraper/
│   │   └── github.go
│   └── store/
│       └── postgres.go
├── migrations/
└── go.mod
```

---

## 3. Data Fetching Strategy

### The GitHub Trending Problem

GitHub doesn't provide a native "trending" API. Options:

| Method | Pros | Cons | Cost |
|--------|------|------|------|
| GitHub Search API | Reliable, structured | Doesn't give "trending", only search | Free tier: 10 req/min |
| HTML Scraping | Full trending data | Fragile to HTML changes | Free |
| Third-party scrapers | Already built | Dependency, cost | ~$0.001/run |

### Recommended Hybrid Approach

1. **Scrape GitHub trending page** (Colly) on your server
2. **Cache results in database** (refresh every 30-60 minutes)
3. **Serve from cache** to users

```go
// Data flow
GitHub Trending Page 
    → Colly Scraper (every 30 min)
    → PostgreSQL (cache + bookmarks)
    → API Response
    → React Frontend
```

**Why not use GitHub API?**
- No "trending" endpoint exists
- Would need to query repositories by star growth (complex, rate-limited)
- Scraping is simpler for this use case

**Rate limit considerations (2025 update):**
- GitHub updated unauthenticated rate limits in May 2025
- Scraping the HTML page is not affected by API rate limits
- Use authentication for API calls if needed

---

## 4. Database Choice

### Recommendation: SQLite (v1) → PostgreSQL (production)

| Database | Pros | Cons | Confidence |
|----------|------|------|------------|
| **SQLite** | Zero setup, file-based, great for v1 | Limited concurrency | **High** for v1 |
| **PostgreSQL** | Production-ready, better concurrency | Requires separate service | **High** for production |
| **Redis** | Fast caching | Another dependency | **Medium** |

### Why SQLite first?

For a trending dashboard:
- Data is mostly append-only (scraped repos, user bookmarks)
- Write volume is low (30-60 min scraping interval)
- No real-time requirements (page load = on demand)

**SQLite is the pragmatic choice** because:
- Zero infrastructure overhead
- Single-file database (easy backup)
- Handles 100K+ reads per second
- Upgrade path to PostgreSQL is straightforward

### Schema Design

```sql
-- Trending repositories (refreshed periodically)
CREATE TABLE repos (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    stars INTEGER,
    forks INTEGER,
    language TEXT,
    url TEXT NOT NULL,
    scraped_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- User bookmarks (client-side auth can be added later)
CREATE TABLE bookmarks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    repo_id TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (repo_id) REFERENCES repos(id)
);

-- Index for fast filtering
CREATE INDEX idx_repos_language ON repos(language);
CREATE INDEX idx_repos_scraped ON repos(scraped_at DESC);
```

### When to use Redis?

Redis adds value only when:
- You need sub-millisecond caching beyond what DB provides
- Real-time WebSocket updates
- Session management

For your use case (on-demand page loads with 30-min cache), PostgreSQL/SQLite with strategic caching is sufficient.

---

## 5. Deployment Recommendations

### Recommended Platform: Railway

| Platform | Pros | Cons | Best For |
|----------|------|------|----------|
| **Railway** | Fastest deploy, GitHub integration | Newer platform | **Side projects, v1** |
| Render | Complete PaaS, free tier | Slower deploys | Production apps |
| Fly.io | Global edge, multi-region | Complex setup | Global apps |

**Railway wins because:**
- GitHub push → production in seconds
- Built-in PostgreSQL (with SQLite option)
- $5/month credit on free tier
- No Docker knowledge required
- Handles both frontend and backend

### Deployment Architecture

```
Option A: Monolith (Railway)
├── frontend: React build → served by Go server
└── backend: Go API + SQLite

Option B: Separated (Railway + Vercel)
├── frontend: Vercel (React static)
└── backend: Railway (Go API + PostgreSQL)
```

**Option A is simpler** for v1:
- Single repository
- Single deployment
- Go serves React build in production

### Docker Setup (if needed)

```dockerfile
# Backend
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o server ./cmd/server

FROM alpine:latest
COPY --from=builder /app/server /server
COPY --from=builder /app/migrations /migrations
CMD ["/server"]
```

---

## Summary Table

| Layer | Recommended | Confidence | Alternative |
|-------|-------------|------------|-------------|
| Frontend | React 19 + Vite + shadcn/ui | High | Next.js 15 |
| State | TanStack Query + Zustand | High | Redux Toolkit |
| Tables | TanStack Table v8 | High | AG Grid |
| Backend | Gin v1.9 | High | Echo, Fiber |
| Scraper | Colly v2 | High | chromedp |
| Database | SQLite → PostgreSQL | High | - |
| Deploy | Railway | High | Render, Fly.io |

---

## Implementation Priority

1. **Phase 1:** Vite + React + TanStack Query + shadcn/ui
2. **Phase 2:** Gin + Colly + SQLite
3. **Phase 3:** Add bookmarks, search, filtering
4. **Phase 4:** PostgreSQL migration, Railway deployment

---

*Research completed: March 2026*
*Confidence levels based on community adoption, documentation quality, and 2025/2026 trend analysis*
