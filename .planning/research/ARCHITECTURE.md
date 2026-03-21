# GitHub Trending Dashboard - Architecture Document

## Overview

A monorepo-based dashboard to track GitHub trending repositories. React frontend, Go backend. Real-time updates on page load. No authentication for v1.

---

## System Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              CLIENT (Browser)                                │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                        React SPA (Vite)                              │    │
│  │   ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐   │    │
│  │   │ TanStack    │  │  Zustand    │  │   shadcn/ui +           │   │    │
│  │   │  Query      │  │  (filters)  │  │   Tailwind CSS          │   │    │
│  │   │  (server    │  │             │  │                         │   │    │
│  │   │  state)     │  │             │  │                         │   │    │
│  │   └─────────────┘  └─────────────┘  └─────────────────────────┘   │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      │ HTTP/JSON (REST)
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           SERVER (Go Binary)                                 │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                      chi Router + Middleware                         │    │
│  │   ┌──────────────┐  ┌──────────────┐  ┌────────────────────────┐   │    │
│  │   │ CORS         │  │ Logger       │  │ Recovery              │   │    │
│  │   │ Middleware   │  │ Middleware   │  │ Middleware            │   │    │
│  │   └──────────────┘  └──────────────┘  └────────────────────────┘   │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                      │                                       │
│  ┌───────────────────────────────────▼───────────────────────────────────┐  │
│  │                         Handler Layer                                 │  │
│  │   ┌─────────────────────┐  ┌─────────────────────────────────────┐   │  │
│  │   │ GET /api/trending   │  │ GET /api/repositories/:id           │   │  │
│  │   │ GET /api/languages  │  │ GET /health                         │   │  │
│  │   └─────────────────────┘  └─────────────────────────────────────┘   │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                                      │                                       │
│  ┌───────────────────────────────────▼───────────────────────────────────┐  │
│  │                         Service Layer                                 │  │
│  │   ┌─────────────────────┐  ┌─────────────────────────────────────┐   │  │
│  │   │ TrendingService    │  │ RepositoryService                  │   │  │
│  │   │ - GetTrending()     │  │ - GetByID()                        │   │  │
│  │   │ - Filter()          │  │ - Search()                        │   │  │
│  │   └─────────────────────┘  └─────────────────────────────────────┘   │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                                      │                                       │
│  ┌───────────────────────────────────▼───────────────────────────────────┐  │
│  │                      Repository Layer (Ports)                        │  │
│  │   ┌─────────────────────┐  ┌─────────────────────────────────────┐   │  │
│  │   │ GitHubRepository   │  │ CacheRepository                    │   │  │
│  │   │ (adapter)          │  │ (memory/redis)                     │   │  │
│  │   └─────────────────────┘  └─────────────────────────────────────┘   │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      │ GitHub REST API
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           GitHub API (External)                              │
│                        api.github.com/search/repositories                                            │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Component Boundaries

| Component | Responsibility | Boundaries |
|-----------|----------------|------------|
| **Handler** | HTTP parsing, validation, response formatting | Only talks to Service |
| **Service** | Business logic, caching strategy | Only talks to Repository interfaces |
| **Repository** | Data access (GitHub API, cache) | Implements port interfaces |
| **Frontend** | UI rendering, user interactions | Only talks to API endpoints |

---

## 1. Architecture Decision: Monolith (Recommended for v1)

### Why Monolith Over Microservices

| Factor | Monolith | Microservices |
|--------|----------|---------------|
| **Complexity** | Single deploy | Multiple services, service mesh |
| **Development Speed** | Fast to start | Slower setup |
| **GitHub Trending Scope** | Fits in one service | Over-engineered |
| **Team Size** | 1-5 developers | 10+ developers |
| **v1 Requirements** | Real-time on page load | Would need orchestration |

**Recommendation**: Start with a single Go binary that serves both the API and potentially static frontend files. This gives you:
- Single deployment unit
- No network latency between services
- Easy debugging
- Simple CI/CD

---

## 2. Go Backend Structure: Clean Architecture

### Recommended Directory Layout

```
githubhot/
├── cmd/
│   └── server/
│       └── main.go              # Entry point, wire dependencies
│
├── internal/
│   ├── handler/
│   │   ├── trending.go          # Trending endpoints
│   │   ├── repository.go        # Repository detail endpoints
│   │   └── health.go            # Health check
│   │
│   ├── service/
│   │   ├── trending.go          # Business logic for trending
│   │   └── repository.go        # Business logic for repo details
│   │
│   ├── repository/
│   │   ├── github.go            # GitHub API adapter
│   │   └── cache.go             # In-memory cache adapter
│   │
│   ├── model/
│   │   ├── repository.go        # Domain models
│   │   └── trending.go          # Trending models
│   │
│   ├── middleware/
│   │   ├── cors.go              # CORS handling
│   │   ├── logger.go            # Request logging
│   │   └── recovery.go          # Panic recovery
│   │
│   └── router/
│       └── router.go            # Route definitions
│
├── pkg/
│   └── api/
│       └── response.go          # Standard API response helpers
│
├── go.mod
└── go.sum
```

### Layer Dependency Rules

```
┌─────────────────────────────────────────────────────┐
│                    main.go                          │
│         (wires everything together)                  │
└────────────────────────┬────────────────────────────┘
                         │ injects
                         ▼
┌─────────────────────────────────────────────────────┐
│                   Handler                           │
│     (depends on: Service interfaces)                │
│     does NOT know about: Repository implementation   │
└────────────────────────┬────────────────────────────┘
                         │ calls
                         ▼
┌─────────────────────────────────────────────────────┐
│                   Service                            │
│    (depends on: Repository interfaces)               │
│    does NOT know about: HTTP, GitHub API client      │
└────────────────────────┬────────────────────────────┘
                         │ calls
                         ▼
┌─────────────────────────────────────────────────────┐
│                 Repository (Port)                    │
│              (interface definitions)                │
└────────────────────────┬────────────────────────────┘
                         │ implemented by
                         ▼
┌─────────────────────────────────────────────────────┐
│              Repository (Adapter)                    │
│       GitHub API client, Cache implementation        │
│              (no upstream dependencies)              │
└─────────────────────────────────────────────────────┘
```

### Key Code Example: Port Interface

```go
// internal/service/repository.go (port definition lives here)
package service

type RepositoryPort interface {
    GetTrending(ctx context.Context, language string, since string) ([]model.Repository, error)
    GetByID(ctx context.Context, owner, repo string) (*model.Repository, error)
}

// internal/repository/github.go (adapter implementation)
package repository

type GitHubAdapter struct {
    client   *http.Client
    cache    CachePort
    baseURL  string
}

func NewGitHubAdapter(cache CachePort) *GitHubAdapter {
    return &GitHubAdapter{
        client:  &http.Client{Timeout: 30 * time.Second},
        cache:   cache,
        baseURL: "https://api.github.com",
    }
}
```

### Framework Choice: chi vs Gin vs stdlib

| Framework | Pros | Cons | Recommendation |
|-----------|------|------|----------------|
| **chi** | Lightweight, idiomatic, middleware ecosystem | Smaller community than Gin | **Recommended** - minimal deps |
| **Gin** | Fast, feature-rich, popular | More dependencies, larger binary | Good if you need more features |
| **stdlib** | Zero dependencies | More boilerplate | OK for very simple APIs |

**Recommendation**: Use **chi** for minimal dependencies while still having good middleware support.

---

## 3. GitHub Data Fetching Strategy: Hybrid Approach

### The Problem

GitHub API rate limits:
- **Unauthenticated**: 60 requests/hour
- **Authenticated (PAT)**: 5,000 requests/hour
- **Search API**: 30 requests/minute (separate limit)

### Recommended Strategy: Cron + Cache

```
┌─────────────────────────────────────────────────────────────────┐
│                    Hybrid Fetching Strategy                     │
│                                                                  │
│  ┌──────────────┐         ┌──────────────┐        ┌───────────┐ │
│  │  Background  │────────▶│   In-Memory  │◀───────│  On-Demand│ │
│  │  Cron Job    │         │    Cache     │        │   Fetch   │ │
│  │  (every 30m) │         │   (TTL: 1hr) │        │   Fallback│ │
│  └──────────────┘         └──────────────┘        └───────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### Implementation

```go
// internal/service/trending.go
package service

type TrendingService struct {
    githubRepo RepositoryPort
    cache      CachePort
    cacheTTL   time.Duration
}

func (s *TrendingService) GetTrending(ctx context.Context, language, since string) ([]model.Repository, error) {
    cacheKey := fmt.Sprintf("trending:%s:%s", language, since)
    
    // 1. Try cache first
    if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
        return cached, nil
    }
    
    // 2. Fetch from GitHub
    repos, err := s.githubRepo.GetTrending(ctx, language, since)
    if err != nil {
        return nil, err
    }
    
    // 3. Update cache asynchronously
    go func() {
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        s.cache.Set(ctx, cacheKey, repos, s.cacheTTL)
    }()
    
    return repos, nil
}
```

### GitHub API Best Practices

1. **Use Conditional Requests**
   ```go
   req.Header.Set("If-None-Match", etag)
   // Returns 304 Not Modified if unchanged (free)
   ```

2. **Handle Rate Limits**
   ```go
   func (a *GitHubAdapter) shouldRetry(resp *http.Response) bool {
       if resp.StatusCode == 429 {
           reset := resp.Header.Get("X-RateLimit-Reset")
           // Wait until reset time
           return true
       }
       return false
   }
   ```

3. **Paginate for Complete Data**
   - GitHub search returns max 100 results per page
   - Fetch multiple pages in parallel with rate limiting

---

## 4. React Frontend Structure: Feature-Based with Shared Packages

### Recommended Monorepo Structure

```
githubhot/
├── apps/
│   └── web/                          # React SPA
│       ├── src/
│       │   ├── app/                  # App-level (providers, routing)
│       │   │   ├── App.tsx
│       │   │   ├── providers.tsx
│       │   │   └── router.tsx
│       │   │
│       │   ├── pages/                # Route pages
│       │   │   ├── home/
│       │   │   │   └── HomePage.tsx
│       │   │   └── repository/
│       │   │       └── RepositoryPage.tsx
│       │   │
│       │   ├── features/             # Business features
│       │   │   └── trending/
│       │   │       ├── api/         # API calls (TanStack Query hooks)
│       │   │       ├── components/  # Feature-specific UI
│       │   │       └── hooks/        # Custom hooks
│       │   │
│       │   ├── widgets/              # Composed UI blocks
│       │   │   ├── RepositoryCard/
│       │   │   ├── LanguageFilter/
│       │   │   └── TrendingTable/
│       │   │
│       │   └── lib/                 # Utilities
│       │       └── utils.ts
│       │
│       ├── package.json
│       └── vite.config.ts
│
├── packages/
│   ├── ui/                          # Shared UI components
│   │   ├── src/
│   │   │   ├── components/          # shadcn/ui components
│   │   │   ├── Button.tsx
│   │   │   ├── Card.tsx
│   │   │   ├── Table.tsx
│   │   │   └── index.ts
│   │   └── package.json
│   │
│   └── shared/
│       ├── src/
│       │   ├── types/               # Shared TypeScript types
│       │   └── api-contract/        # API response types
│       └── package.json
│
├── turbo.json                       # Turborepo config
├── package.json
└── tsconfig.base.json
```

### State Management Strategy

```
┌─────────────────────────────────────────────────────────────────┐
│                    State Management Layers                        │
│                                                                  │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │  TanStack Query (React Query) - Server State                 ││
│  │  • API fetching, caching, background refetch                 ││
│  │  • Automatic deduplication                                   ││
│  │  • Stale-while-revalidate                                    ││
│  └─────────────────────────────────────────────────────────────┘│
│                              │                                   │
│                              ▼                                   │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │  Zustand - Client State                                     ││
│  │  • UI preferences (theme, sidebar collapsed)                ││
│  │  • Filter state (selected language, date range)             ││
│  │  • Local-only mutations                                      ││
│  └─────────────────────────────────────────────────────────────┘│
│                                                                  │
│  • useState for component-local state                            │
│  • URL params for shareable filter state                         │
└─────────────────────────────────────────────────────────────────┘
```

### Example: TanStack Query Hook

```tsx
// apps/web/src/features/trending/api/useTrending.ts
import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';

export function useTrending(language?: string, since?: 'daily' | 'weekly' | 'monthly') {
  return useQuery({
    queryKey: ['trending', { language, since }],
    queryFn: () => api.getTrending({ language, since }),
    staleTime: 5 * 60 * 1000, // 5 minutes
    gcTime: 30 * 60 * 1000,   // 30 minutes cache
    refetchOnWindowFocus: true,
  });
}
```

### Example: Zustand Store for Filters

```tsx
// apps/web/src/features/trending/hooks/useTrendingFilters.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface FilterState {
  language: string | null;
  since: 'daily' | 'weekly' | 'monthly';
  setLanguage: (lang: string | null) => void;
  setSince: (since: 'daily' | 'weekly' | 'monthly') => void;
}

export const useTrendingFilters = create<FilterState>()(
  persist(
    (set) => ({
      language: null,
      since: 'daily',
      setLanguage: (language) => set({ language }),
      setSince: (since) => set({ since }),
    }),
    { name: 'trending-filters' }
  )
);
```

---

## 5. API Design: REST with Standard Patterns

### Base URL Structure

```
/api/v1/trending
/api/v1/repositories/{owner}/{repo}
/api/v1/languages
/api/v1/health
```

### Endpoints

#### GET /api/v1/trending

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `language` | string | null | Filter by language (e.g., "go", "typescript") |
| `since` | string | "daily" | Time range: "daily", "weekly", "monthly" |
| `limit` | number | 30 | Max results (1-100) |

**Response:**
```json
{
  "data": [
    {
      "id": 123456789,
      "name": "repository-name",
      "fullName": "owner/repository-name",
      "description": "A great project",
      "language": "Go",
      "stars": 15000,
      "forks": 1200,
      "todayStars": 45,
      "url": "https://github.com/owner/repo",
      "owner": {
        "login": "owner",
        "avatarUrl": "https://avatars.githubusercontent.com/..."
      }
    }
  ],
  "meta": {
    "count": 30,
    "cached": true,
    "cachedAt": "2026-03-21T10:00:00Z"
  }
}
```

#### GET /api/v1/repositories/{owner}/{repo}

**Response:**
```json
{
  "data": {
    "id": 123456789,
    "name": "repository-name",
    "fullName": "owner/repository-name",
    "description": "A great project",
    "language": "Go",
    "stars": 15000,
    "forks": 1200,
    "openIssues": 45,
    "subscribersCount": 120,
    "url": "https://github.com/owner/repo",
    "homepage": "https://project.dev",
    "topics": ["golang", "api", "cli"],
    "license": "MIT",
    "createdAt": "2021-01-15T00:00:00Z",
    "updatedAt": "2026-03-20T14:30:00Z",
    "pushedAt": "2026-03-21T08:00:00Z",
    "owner": {
      "login": "owner",
      "avatarUrl": "https://avatars.githubusercontent.com/..."
    }
  }
}
```

### Standard Error Response

```json
{
  "error": {
    "code": "RATE_LIMITED",
    "message": "GitHub API rate limit exceeded. Try again in 5 minutes.",
    "details": {
      "retryAfter": 300
    }
  }
}
```

### API Response Wrapper

```go
// pkg/api/response.go
package api

type Response[T any] struct {
    Data T         `json:"data"`
    Meta *Meta     `json:"meta,omitempty"`
}

type Meta struct {
    Count    int       `json:"count,omitempty"`
    Cached   bool      `json:"cached,omitempty"`
    CachedAt time.Time `json:"cachedAt,omitempty"`
}

type ErrorResponse struct {
    Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
    Code    string                 `json:"code"`
    Message string                 `json:"message"`
    Details map[string]interface{} `json:"details,omitempty"`
}
```

---

## 6. Suggested Build Order (Dependencies)

Build in this order to establish foundations before adding complexity:

```
Phase 1: Project Foundation
├── 1.1 Initialize monorepo with Turborepo
├── 1.2 Set up shared TypeScript config
├── 1.3 Configure linting (ESLint) and formatting (Prettier)
└── 1.4 Set up CI/CD pipeline basics

Phase 2: Go Backend Core
├── 2.1 Implement domain models (Repository, Trending)
├── 2.2 Build repository port interfaces
├── 2.3 Implement GitHub API adapter (basic fetch)
├── 2.4 Add in-memory cache
├── 2.5 Build service layer with caching logic
├── 2.6 Create handler layer
├── 2.7 Wire up chi router + middleware
└── 2.8 Add health endpoint

Phase 3: API Completion
├── 3.1 Add rate limiting handling
├── 3.2 Implement conditional requests (ETag)
├── 3.3 Add structured logging
├── 3.4 Error handling standardization
└── 3.5 API documentation (OpenAPI)

Phase 4: Frontend Foundation
├── 4.1 Set up Vite + React + TypeScript
├── 4.2 Configure Tailwind CSS + shadcn/ui
├── 4.3 Set up TanStack Query provider
├── 4.4 Build shared UI components
└── 4.5 Create API client with types

Phase 5: Frontend Features
├── 5.1 Build layout (sidebar, header)
├── 5.2 Create RepositoryCard component
├── 5.3 Build trending page with filters
├── 5.4 Add Zustand store for filters
├── 5.5 Build repository detail page
└── 5.6 Add loading and error states

Phase 6: Polish
├── 6.1 Add dark mode toggle
├── 6.2 Optimize performance (React.memo, code splitting)
├── 6.3 Add skeleton loaders
├── 6.4 Implement empty states
└── 6.5 Mobile responsiveness

Phase 7: Observability
├── 7.1 Add backend metrics (Prometheus)
├── 7.2 Add frontend error tracking
├── 7.3 Set up structured logging aggregation
└── 7.4 Add request tracing
```

---

## 7. Technology Stack Summary

| Layer | Technology | Why |
|-------|------------|-----|
| **Monorepo Tool** | Turborepo | Simple config, excellent caching |
| **Go Framework** | chi | Lightweight, idiomatic, good middleware |
| **Go Cache** | go-cache (in-memory) or Redis | Simple TTL-based caching |
| **React Framework** | Vite | Fast dev server, optimized builds |
| **UI Components** | shadcn/ui + Tailwind | Accessible, copy-paste ownership |
| **Server State** | TanStack Query | Best-in-class caching, deduplication |
| **Client State** | Zustand | Minimal boilerplate, good DX |
| **Data Tables** | TanStack Table | Headless, full control |
| **Charts** | Recharts | Works well with shadcn/ui |

---

## 8. Key Files to Create First

```
# 1. Monorepo root
githubhot/
├── package.json
├── turbo.json
├── tsconfig.base.json
└── .gitignore

# 2. Go backend
githubhot/cmd/server/main.go
githubhot/internal/model/repository.go
githubhot/internal/repository/github.go
githubhot/internal/service/trending.go
githubhot/internal/handler/trending.go
githubhot/internal/router/router.go

# 3. Frontend
githubhot/apps/web/src/app/App.tsx
githubhot/apps/web/src/features/trending/api/useTrending.ts
githubhot/apps/web/src/pages/home/HomePage.tsx

# 4. Shared
githubhot/packages/shared/src/types/repository.ts
githubhot/packages/ui/src/index.ts
```

---

## Appendix: Alternative Approaches Considered

### Why Not GraphQL?

GraphQL is excellent for complex data relationships but adds overhead for this use case:
- GitHub API is REST-based (would need to transform)
- Simple CRUD-like operations don't benefit much
- More complex client setup (Apollo vs TanStack Query)

**Use GraphQL if**: You need flexible querying, multiple data sources, or real-time subscriptions.

### Why Not Nx?

Nx is more powerful but has higher learning curve:
- Better for: Large teams (10+), multiple frameworks, strict boundaries
- Overkill for: 1-5 developers, single frontend + backend

**Use Nx if**: You anticipate rapid team growth or need code generation/architectural enforcement.

### Why Not Next.js for Frontend?

Next.js is excellent but SSR adds complexity:
- CSR (SPA) is simpler for dashboards that refresh on load
- No SEO requirements
- Easier deployment (single static build)

**Use Next.js if**: You need SSR, SSG, or API routes in the frontend.
